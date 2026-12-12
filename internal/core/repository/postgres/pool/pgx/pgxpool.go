package core_pgx_pool

import (
	"context"
	"fmt"
	"time"

	core_postgres_pool "github.com/ForLone/practice_more/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5/pgxpool"
)


type Pool struct{
	*pgxpool.Pool
	optTimeout time.Duration
}

func NewConnPool(
	config Config, ctx context.Context,
) (*Pool, error){
	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		config.User, config.Password, config.Host, config.Port, config.Database,
	)
	pgxconfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil{
		return nil, fmt.Errorf("parse pgxconfig: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, pgxconfig)
	if err != nil{
		return nil, fmt.Errorf("create pgxpool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil{
		return nil, fmt.Errorf("pgxpool ping: %w", err)
	}
	return &Pool{
		Pool: pool,
		optTimeout: config.Timeout,
	}, nil
}

func (p *Pool) Query(
	ctx context.Context, 
	sql string, 
	args ...any,
) (core_postgres_pool.Rows, error){
	rows, err := p.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgxRows{rows}, nil
}

func (p *Pool) QueryRow(
	ctx context.Context, 
	sql string, 
	args ...any,
) core_postgres_pool.Row {
	row := p.Pool.QueryRow(ctx, sql, args...)
	return pgxRow{row}
}

	
func (p *Pool) Exec(
	ctx context.Context, 
	sql string, 
	arguments ...any,
) (core_postgres_pool.CommandTag, error){
	tag, err := p.Pool.Exec(ctx, sql, arguments...)
	if err != nil{
		return nil, err
	}
	return pgxCommandTag{tag}, nil
}

func (c *Pool) OpTimeout() time.Duration{
	return c.optTimeout
}