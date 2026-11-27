package sql

import "time"

type Model struct{
	Id int64
	Title string
	Description string
	Completed bool
	Created_at time.Time
	Completed_at *time.Time
}


type UpdateTask struct{
	Id int
	Title *string
	Description *string
	Completed *bool
}