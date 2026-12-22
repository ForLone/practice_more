package postgres_tasks_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_errors "github.com/ForLone/practice_more/internal/core/errors"
	core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"
)

func (r *TaskRepository) CreateTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO todoapp.tasks (title, description, completed, created_at, completed_at, author_user_id) 
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, version, title, description, completed, created_at, completed_at, author_user_id;
	`

	row := r.pool.QueryRow(
		ctx, query,
		task.Title,
		task.Description,
		task.Completed,
		task.Created_at,
		task.Completed_at,
		task.AuthorUserId,
	)
	var taskModel TaskModel

	if err := taskModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrViolatesForeignKey) {
			return domain.Task{}, fmt.Errorf(
				"%v: user with id = '%d': %w",
				err, task.AuthorUserId, core_errors.ErrNotFound,
			)
		}
		return domain.Task{}, fmt.Errorf("scan error: %w", err)
	}
	taskDomain := taskDomainFromModel(taskModel)
	return taskDomain, nil
}
