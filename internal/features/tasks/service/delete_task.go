package tasks_service

import (
	"context"
	"fmt"
)

func (s *TasksService) DeleteTask(ctx context.Context, task_id int) error{
	err := s.tasksRepository.DeleteTask(ctx, task_id)
	if err != nil{
		return fmt.Errorf("repository error: %w", err)
	}
	return nil
}