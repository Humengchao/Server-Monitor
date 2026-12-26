package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// The visible timeline is capped, so a long failed turn can have its user
// message outside the returned events.
func (t AITask) LatestUserMessage() string {
	var messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	if json.Unmarshal(t.Messages, &messages) != nil {
		return ""
	}
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return messages[i].Content
		}
	}
	return ""
}

// A failed run can stop after recording a tool call and before saving its
// reply. Complete that turn from the operation record before adding a user
// message. This changes the model context and never queues an old operation.
func completeFailedAIToolReplies(ctx context.Context, tx *sql.Tx, task AITask) (json.RawMessage, error) {
	var messages []json.RawMessage
	if err := json.Unmarshal(task.Messages, &messages); err != nil {
		return nil, err
	}
	replied := make(map[string]bool)
	for i := len(messages) - 1; i >= 0; i-- {
		var message struct {
			Role       string `json:"role"`
			ToolCallID string `json:"tool_call_id"`
			ToolCalls  []struct {
				ID string `json:"id"`
			} `json:"tool_calls"`
		}
		if err := json.Unmarshal(messages[i], &message); err != nil {
			return nil, err
		}
		if message.Role == "tool" {
			replied[message.ToolCallID] = true
			continue
		}
		repaired := messages
		for _, call := range message.ToolCalls {
			if replied[call.ID] {
				continue
			}
			var reply struct {
				Status   string `json:"status"`
				Error    string `json:"error,omitempty"`
				ExitCode *int   `json:"exit_code,omitempty"`
			}
			err := tx.QueryRowContext(ctx, `SELECT status,error,exit_code FROM ai_actions WHERE task_id=$1 AND call_id=$2`, task.ID, call.ID).
				Scan(&reply.Status, &reply.Error, &reply.ExitCode)
			if errors.Is(err, sql.ErrNoRows) {
				reply.Status = "rejected"
				reply.Error = "The previous attempt ended before this operation was started."
			} else if err != nil {
				return nil, err
			}
			content, _ := json.Marshal(reply)
			result, _ := json.Marshal(map[string]string{"role": "tool", "tool_call_id": call.ID, "content": string(content)})
			repaired = append(repaired, result)
		}
		if len(repaired) > len(messages) {
			return json.Marshal(repaired)
		}
		break
	}
	return task.Messages, nil
}
