package sql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)




// func ScanModel(model *Model) (*int64, *string, *string, *bool, *time.Time, **time.Time) {
// 	reflect.TypeOf(model)
// 	return &model.id, &model.title, &model.description, 
// 	&model.completed, &model.created_at, &model.completed_at
// }
func PrintTask(model Model){
	fmt.Printf(`--------------------
"id": %d,
"title": %s,
"description": %s,
"completed": %t,
"created_at": %v,
"completed_at": %v
`, model.Id, model.Title, model.Description, 
model.Completed, model.Created_at, model.Completed_at)
}

func SelectRows(ctx context.Context, conn *pgx.Conn) error{
	rows, err := conn.Query(ctx, `
		SELECT id, title, description, completed, created_at, completed_at
		FROM tasks 
		WHERE completed = false;
	`)
	if err != nil{
		return(err)
	}
	defer rows.Close()
	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[Model])
	for _, user := range users{
		PrintTask(user)
	}
	return nil
		
}