package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"server-monitor/internal/testdb"
)

func TestAITaskHistoryArchiveRestoreAndDelete(t *testing.T) {
	db := testdb.Open(t)
	user, server, _ := testdb.Seed(t, db)
	foreign, _, _ := testdb.Seed(t, db)
	ctx := context.Background()
	otherServer := uuid.New()
	if _, err := db.Exec(`INSERT INTO servers(id,user_id,name,host) VALUES($1,$2,'other','192.0.2.2')`, otherServer, user); err != nil {
		t.Fatal(err)
	}
	task := seedAITask(t, db, user, server)
	if _, err := SetAITaskArchived(ctx, db, task.ID, user, true); !errors.Is(err, ErrAITaskHistoryActive) {
		t.Fatal("queued task archived", err)
	}
	if err := DeleteAITask(ctx, db, task.ID, user); !errors.Is(err, ErrAITaskHistoryActive) {
		t.Fatal("queued task deleted", err)
	}
	if _, err := SetAITaskArchived(ctx, db, task.ID, foreign, true); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign task archive", err)
	}
	if err := DeleteAITask(ctx, db, task.ID, foreign); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign task deletion", err)
	}
	claimed, err := ClaimAITask(ctx, db, "history-worker")
	if err != nil || claimed.ID != task.ID {
		t.Fatal("claim task", err)
	}
	action := AIAction{CallID: "history-action", ToolName: "inspect_server", Summary: "Read server metadata", Arguments: json.RawMessage(`{}`)}
	if err = InsertAIAction(ctx, db, task.ID, claimed.WorkerID, &action); err != nil {
		t.Fatal(err)
	}
	conversation := json.RawMessage(`[{"role":"user","content":"install nginx"},{"role":"assistant","content":"Service inspected"}]`)
	if err = SaveAIConversation(ctx, db, task.ID, claimed.WorkerID, conversation, "Service inspected", 10, 3); err != nil {
		t.Fatal(err)
	}
	if err = FinishAITask(ctx, db, task.ID, claimed.WorkerID, "completed", ""); err != nil {
		t.Fatal(err)
	}
	active := seedAITask(t, db, user, otherServer)
	checkList := func(view string, showTask bool) {
		t.Helper()
		tasks, running, next, err := ListAITaskHistory(ctx, db, user, 1, "", view)
		if err != nil || next != "" || len(running) != 1 || running[0].ID != active.ID {
			t.Fatalf("%s: active count=%d cursor=%q err=%v", view, len(running), next, err)
		}
		if showTask && (len(tasks) != 1 || tasks[0].ID != task.ID) || !showTask && len(tasks) != 0 {
			t.Fatalf("%s: unexpected task count %d", view, len(tasks))
		}
	}
	checkList("history", true)
	checkList("archived", false)
	archived, err := SetAITaskArchived(ctx, db, task.ID, user, true)
	if err != nil || archived.ArchivedAt == nil {
		t.Fatal("archive task", err)
	}
	repeat, err := SetAITaskArchived(ctx, db, task.ID, user, true)
	if err != nil || repeat.ArchivedAt == nil || !repeat.ArchivedAt.Equal(*archived.ArchivedAt) {
		t.Fatal("archive retry changed timestamp", err)
	}
	checkList("history", false)
	checkList("archived", true)
	if _, events, actions, err := AITaskDetails(ctx, db, task.ID, user); err != nil || len(events) < 2 || len(actions) != 1 {
		t.Fatal("archived conversation unreadable", err)
	}
	if _, err := ContinueAITask(ctx, db, task.ID, user, uuid.New(), "Check configuration"); !errors.Is(err, ErrAITaskArchived) {
		t.Fatal("archived conversation continued", err)
	}
	restored, err := SetAITaskArchived(ctx, db, task.ID, user, false)
	if err != nil || restored.ArchivedAt != nil {
		t.Fatal("restore task", err)
	}
	checkList("history", true)
	checkList("archived", false)
	if _, err = ContinueAITask(ctx, db, task.ID, user, uuid.New(), "Check configuration"); err != nil {
		t.Fatal("restored conversation cannot continue", err)
	}
	if _, err = CancelAITask(ctx, db, task.ID, user); err != nil {
		t.Fatal(err)
	}
	if _, err = SetAITaskArchived(ctx, db, task.ID, user, true); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = DeleteAITask(ctx, db, task.ID, user); err != nil {
			t.Fatal("delete task", err)
		}
	}
	checkList("history", false)
	checkList("archived", false)
	if _, _, _, err = AITaskDetails(ctx, db, task.ID, user); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("deleted conversation readable", err)
	}
	if _, err = SetAITaskArchived(ctx, db, task.ID, user, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("deleted conversation restored", err)
	}
	if _, err = FindAITaskRequest(ctx, db, user, task.RequestID); !errors.Is(err, ErrAIRequestConflict) {
		t.Fatal("deleted creation request was reusable", err)
	}
	if err = CreateAITask(ctx, db, &task); !errors.Is(err, ErrAIRequestConflict) {
		t.Fatal("deleted conversation recreated", err)
	}
	var prompt, messages string
	if err = db.QueryRow(`SELECT prompt,messages FROM ai_tasks WHERE id=$1`, task.ID).Scan(&prompt, &messages); err != nil || prompt != "" || messages != "[]" {
		t.Fatal("deleted task still contains conversation text", err)
	}
	var conversationEvents, recordedActions int
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM ai_events WHERE task_id=$1 AND kind IN ('user','assistant')), (SELECT count(*) FROM ai_actions WHERE task_id=$1)`, task.ID).Scan(&conversationEvents, &recordedActions); err != nil || conversationEvents != 0 || recordedActions != 1 {
		t.Fatal("delete did not preserve operation records alone", err)
	}
}
