package postgres_tasks_repository

import (
	"context"
	"fmt"

	core_errors "github.com/ForLone/practice_more/internal/core/errors"
)

func (r *TaskRepository) DeleteTask(ctx context.Context, task_id int) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()
	query := `
	DELETE FROM todoapp.tasks
	WHERE id=$1;
	`
	commandTag, err := r.pool.Exec(ctx, query, task_id)
	if err != nil {
		return fmt.Errorf("Exec error: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("task with id='%d': %w", task_id, core_errors.ErrNotFound)
	}
	return nil
}
