package models

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"server-monitor/internal/testdb"
)

func TestAIFailedFollowUpPreservesRecordedOperationOutcome(t *testing.T) {
	for _, fixture := range []struct {
		name, actionStatus, replyStatus string
		unknown                         bool
	}{
		{name: "call was never started", replyStatus: "rejected"},
		{name: "saved result survives", actionStatus: "succeeded", replyStatus: "succeeded"},
		{name: "uncertain result blocks continuation", actionStatus: "interrupted", unknown: true},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			ctx := context.Background()
			db := testdb.Open(t)
			user, server, _ := testdb.Seed(t, db)
			task := seedAITask(t, db, user, server)
			const worker = "followup-worker"
			if _, err := ClaimAITask(ctx, db, worker); err != nil {
				t.Fatal(err)
			}
			messages := json.RawMessage(`[{"role":"user","content":"install nginx"},{"role":"assistant","content":"Checking state","tool_calls":[{"id":"read-state","type":"function","function":{"name":"inspect_server","arguments":"{}"}}]}]`)
			if err := SaveAIConversation(ctx, db, task.ID, worker, messages, "Checking state", 6, 2); err != nil {
				t.Fatal(err)
			}
			if fixture.actionStatus != "" {
				action := AIAction{CallID: "read-state", ToolName: "inspect_server", Arguments: json.RawMessage(`{}`)}
				if err := InsertAIAction(ctx, db, task.ID, worker, &action); err != nil {
					t.Fatal(err)
				}
				if err := StartAIAction(ctx, db, task.ID, action.ID, worker); err != nil {
					t.Fatal(err)
				}
				action.Status, action.Unknown = fixture.actionStatus, fixture.unknown
				if err := FinishAIAction(ctx, db, task.ID, worker, action, messages); err != nil {
					t.Fatal(err)
				}
			}
			if err := FinishAITask(ctx, db, task.ID, worker, "failed", "Worker failed to finish the model turn"); err != nil {
				t.Fatal(err)
			}
			stopped, err := GetAITask(ctx, db, task.ID, user)
			if err != nil {
				t.Fatal(err)
			}
			canFollowUp, err := stopped.CanFollowUp(ctx, db)
			if err != nil || canFollowUp == fixture.unknown {
				t.Fatalf("can follow up: %v, error: %v", canFollowUp, err)
			}
			request := uuid.New()
			continued, err := ContinueAITask(ctx, db, task.ID, user, request, "Check the saved result", "readonly")
			if fixture.unknown {
				if !errors.Is(err, ErrAITaskConflict) {
					t.Fatalf("uncertain action accepted follow-up: %v", err)
				}
				return
			}
			if err != nil || continued.ID != task.ID || continued.Status != "queued" || continued.ApprovalMode != "readonly" {
				t.Fatalf("follow-up: status=%s mode=%s error=%v", continued.Status, continued.ApprovalMode, err)
			}
			replay, err := ContinueAITask(ctx, db, task.ID, user, request, "Check the saved result", "readonly")
			var conversation []struct {
				Role       string `json:"role"`
				ToolCallID string `json:"tool_call_id"`
				Content    string `json:"content"`
			}
			if err != nil || json.Unmarshal(replay.Messages, &conversation) != nil || len(conversation) != 4 ||
				conversation[2].Role != "tool" || conversation[2].ToolCallID != "read-state" ||
				conversation[3].Role != "user" || conversation[3].Content != "Check the saved result" {
				t.Fatalf("invalid conversation after retry: %s, error: %v", replay.Messages, err)
			}
			var reply struct{ Status string }
			if err := json.Unmarshal([]byte(conversation[2].Content), &reply); err != nil || reply.Status != fixture.replyStatus {
				t.Fatalf("invalid tool reply: %s, error: %v", conversation[2].Content, err)
			}
			if pending, err := PendingApprovedAIAction(ctx, db, task.ID, user); err != nil || pending != nil {
				t.Fatalf("a previous operation was queued again: %v, error: %v", pending, err)
			}
		})
	}
}
