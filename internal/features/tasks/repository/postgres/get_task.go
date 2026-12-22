package postgres_tasks_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_errors "github.com/ForLone/practice_more/internal/core/errors"
	core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"
)

func (r *TaskRepository)GetTask(ctx context.Context, task_id int) (domain.Task, error){
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		SELECT id, version, title, description, completed, created_at, completed_at, author_user_id
		FROM todoapp.tasks
		WHERE id=$1;
	`
	row := r.pool.QueryRow(ctx, query, task_id)
	var model TaskModel
	if err := model.Scan(row); err != nil{
		if errors.Is(err, core_postgres_pool.ErrNoRows){
			return domain.Task{}, fmt.Errorf("task with id=`%d` not found: %w", task_id, core_errors.ErrNotFound)
		}
		return domain.Task{}, fmt.Errorf("scan error: %w", err)
	}
	taskDomain := taskDomainFromModel(model)
	return taskDomain, nil
}