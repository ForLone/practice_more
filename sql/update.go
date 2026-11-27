package sql

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)


func PrepareUpdate(task UpdateTask) (string, map[string]any, error) {
	var parts []string
	args := make(map[string]any)
	if task.Title != nil{
		parts = append(parts, "title = @Title")
		args["Title"] = task.Title
	}
	if task.Description != nil{
		parts = append(parts, "description = @Description")
		args["Description"] = task.Description
	}
	if task.Completed != nil{
		parts = append(parts, "completed = @Completed")

		if *task.Completed {
			parts = append(parts, "completed_at = @Completed_at")
			args["Completed_at"] = time.Now()
		} else {
			parts = append(parts, "completed_at = @Completed_at")
			args["Completed_at"] = nil
		}
		args["Completed"] = task.Completed
	}
	if len(parts) == 0{
		return "", nil, errors.New("No fields to update")
	}
	args["ID"] = task.Id

	query := "UPDATE tasks SET " + strings.Join(parts, ", ") + " WHERE id = @ID"

	return query, args, nil
}

func Update(ctx context.Context, conn *pgx.Conn, task UpdateTask) error{
	query, args, err := PrepareUpdate(task)
	if err != nil{
		return err
	}
	if _, err := conn.Exec(ctx, query, pgx.NamedArgs(args)); err != nil{
		return err
	}
	return nil
}