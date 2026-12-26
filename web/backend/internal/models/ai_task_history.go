package models

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

func aiTaskFinished(status string) bool {
	switch status {
	case "completed", "failed", "canceled", "interrupted":
		return true
	default:
		return false
	}
}

func SetAITaskArchived(ctx context.Context, db *sql.DB, id, user uuid.UUID, archived bool) (AITask, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return AITask{}, err
	}
	defer tx.Rollback()
	task, err := scanAITask(tx.QueryRowContext(ctx, `SELECT `+aiTaskColumns+` FROM ai_tasks WHERE id=$1 AND user_id=$2 AND deleted_at IS NULL FOR UPDATE`, id, user))
	if err != nil {
		return task, err
	}
	if !aiTaskFinished(task.Status) {
		return task, ErrAITaskHistoryActive
	}
	if archived != (task.ArchivedAt != nil) {
		task, err = scanAITask(tx.QueryRowContext(ctx, `UPDATE ai_tasks SET archived_at=CASE WHEN $2 THEN NOW() ELSE NULL END WHERE id=$1 RETURNING `+aiTaskColumns, id, archived))
		if err != nil {
			return task, err
		}
	}
	return task, tx.Commit()
}

// Delete the conversation text while retaining the task identity and operation
// records. An old request ID cannot recreate work that was already executed.
func DeleteAITask(ctx context.Context, db *sql.DB, id, user uuid.UUID) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var deletedAt *time.Time
	if err = tx.QueryRowContext(ctx, `SELECT status,deleted_at FROM ai_tasks WHERE id=$1 AND user_id=$2 FOR UPDATE`, id, user).Scan(&status, &deletedAt); err != nil {
		return err
	}
	if deletedAt != nil {
		return nil
	}
	if !aiTaskFinished(status) {
		return ErrAITaskHistoryActive
	}
	if _, err = tx.ExecContext(ctx, `UPDATE ai_tasks SET deleted_at=NOW(),archived_at=NULL,prompt='',messages='[]'::jsonb WHERE id=$1`, id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM ai_events WHERE task_id=$1 AND kind IN ('user','assistant')`, id); err != nil {
		return err
	}
	return tx.Commit()
}
