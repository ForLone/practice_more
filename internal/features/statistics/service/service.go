package statistics_service

import (
	"context"
	"time"

	"github.com/ForLone/practice_more/internal/core/domain"
)

type StatisticsService struct {
	statisticsRepository StatisticsRepository
}

type StatisticsRepository interface{
	GetTasks(
		ctx context.Context,
		userID *int,
		from *time.Time,
		to *time.Time,
	)([]domain.Task, error)
}

func NewStattisticsService(
	statisticsRepository StatisticsRepository,
) *StatisticsService{
	return &StatisticsService{
		statisticsRepository: statisticsRepository,
	}
}