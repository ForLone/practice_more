package tasks_service

import (
	"context"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_errors "github.com/ForLone/practice_more/internal/core/errors"
)

func (s *TasksService) GetTasks(ctx context.Context, user_id *int, limit *int, offset *int) ([]domain.Task, error){
	if limit != nil && *limit < 0{
		return nil, fmt.Errorf(
			"limit must not be negative: %w", 
			core_errors.ErrInvalidArgument,
		)
	}
	if offset != nil && *offset < 0{
		return nil, fmt.Errorf(
			"offset must not be negative: %w", 
			core_errors.ErrInvalidArgument,
		)
	}
	tasks, err := s.tasksRepository.GetTasks(ctx, user_id, limit, offset)
	if err != nil{
		return nil, fmt.Errorf("get tasks from repository")
	}
	return tasks, nil
}