package main

import (
	"context"
	"project/sql"
)

func main() {
	ctx := context.Background()
	conn, err := sql.CheckConnection(ctx)
	if err != nil {
		panic(err)
	}
	
}
