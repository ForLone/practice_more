package postgres_tasks_repository

import core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"

type TaskRepository struct{
	pool core_postgres_pool.Pool
}

func NewTasksRepository(
	pool core_postgres_pool.Pool,
)*TaskRepository{
	return &TaskRepository{
		pool: pool,
	}
}