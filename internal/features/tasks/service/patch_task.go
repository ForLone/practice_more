package tasks_service

import (
	"context"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
)

func (s *TasksService)PatchTask(ctx context.Context, task_id int, patch domain.TaskPatch) (domain.Task, error){
	task, err := s.tasksRepository.GetTask(ctx, task_id)
	if err != nil{
		return domain.Task{}, fmt.Errorf("get task: %w", err)
	}
	if err := task.ApplyPatch(patch); err != nil{
		return domain.Task{}, fmt.Errorf("patch task: %w", err)
	}
	domainTask, err := s.tasksRepository.PatchTask(ctx, task_id, task)
	if err != nil{
		return domain.Task{}, fmt.Errorf("repository error: %w", err)
	}
	return domainTask, nil
}