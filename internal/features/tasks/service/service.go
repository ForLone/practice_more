package tasks_service

import (
	"context"

	"github.com/ForLone/practice_more/internal/core/domain"
)




type TasksService struct{
	tasksRepository TasksRepository
}

type TasksRepository interface {
	CreateTask(
		ctx context.Context,
		task domain.Task,
	) (domain.Task, error)
	GetTasks(
		ctx context.Context,
		user_id *int,
		limit *int,
		offset *int,
	) ([]domain.Task, error)
	GetTask(
		ctx context.Context,
		user_id int,
	) (domain.Task, error)
	PatchTask(
		ctx context.Context,
		task_id int,
		task domain.Task,
	) (domain.Task, error)
	DeleteTask(
		ctx context.Context,
		task_id int,
	) error
}


func NewTasksService(tasksRepository TasksRepository) TasksService{
	return TasksService{
		tasksRepository: tasksRepository,
	}
}
