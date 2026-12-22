package postgres_tasks_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_errors "github.com/ForLone/practice_more/internal/core/errors"
	core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"
)

func (r *TaskRepository) PatchTask(ctx context.Context, task_id int, task domain.Task) (domain.Task, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()
	query := `
		UPDATE todoapp.tasks
		SET 
			title=$1,
			description=$2,
			completed=$3,
			completed_at=$4,
			version=version + 1
		WHERE id=$5 AND version=$6
		RETURNING 
			id, 
			version, 
			title, 
			description, 
			completed, 
			created_at, 
			completed_at, 
			author_user_id;
	`
	row := r.pool.QueryRow(
		ctx, 
		query,
		task.Title,
		task.Description,
		task.Completed,
		task.Completed_at,
		task.ID,
		task.Version,
	)
	var model TaskModel
	
	if err := model.Scan(row); err != nil {
		if errors.Is(core_postgres_pool.ErrNoRows, err) {
			return domain.Task{}, fmt.Errorf("task with id ='%d' concurently accessed: %w", task_id, core_errors.ErrNotFound)
		}
		return domain.Task{}, fmt.Errorf("scan error: %w", err)
	}
	taskDomain := taskDomainFromModel(model)
	return taskDomain, nil
}
