package sql

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func InsertRow(ctx context.Context, conn *pgx.Conn) error{
	query := `
	INSERT INTO tasks (title, description, completed, created_at) 
	VALUES ('Домашка', 'Сделать домашку матеше до 20.10.2026', FALSE, $1)
	`
	_, err := conn.Exec(ctx, query, time.Now()) 
	return err
}