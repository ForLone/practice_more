package postgres_tasks_repository

import (
	"context"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
)

func (r *TaskRepository) GetTasks(
	ctx context.Context,
	user_id *int,
	limit *int,
	offset *int,
) ([]domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()
	query := `
		SELECT id, version, title, description, completed, created_at, completed_at, author_user_id
		FROM todoapp.tasks
		%s
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2;
	`

	args := []any{limit, offset}
	if user_id != nil {
		query = fmt.Sprintf(query, "WHERE author_user_id=$3")
		args = append(args, user_id)
	} else {
		query = fmt.Sprintf(query, "")
	}
	rows, err := r.pool.Query(
		ctx, query, args...,
	)
	if err != nil {
		return nil, fmt.Errorf("select tasks: %w", err)
	}
	defer rows.Close()

	var taskModels []TaskModel
	for rows.Next() {
		var taskModel TaskModel
		if err := taskModel.Scan(rows); err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}
		taskModels = append(taskModels, taskModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("next rows: %w", err)
	}

	tasksDomains := taskDomainsFromModels(taskModels)
	return tasksDomains, nil
}
