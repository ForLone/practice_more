package tasks_transport_http

import (
	"context"
	"net/http"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_http_server "github.com/ForLone/practice_more/internal/core/transport/http/server"
)

type TaskHTTPHandler struct {
	tasksService TaskService
}

type TaskService interface {
	CreateTask(ctx context.Context, task domain.Task) (domain.Task, error)
	GetTasks(ctx context.Context, user_id *int, limit *int, offset *int) ([]domain.Task, error)
	GetTask(ctx context.Context, id int) (domain.Task, error)
	PatchTask(
		ctx context.Context,
		task_id int,
		task_patch domain.TaskPatch,
	) (domain.Task, error)
	DeleteTask(
		ctx context.Context,
		task_id int,
	) error
}

func NewTasksHTTPHandler(tasksService TaskService) *TaskHTTPHandler {
	return &TaskHTTPHandler{
		tasksService: tasksService,
	}
}

func (h *TaskHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/tasks",
			Handler: h.CreateTask,
		},
		{
			Method:  http.MethodGet,
			Path:    "/tasks",
			Handler: h.GetTasks,
		},
		{
			Method: http.MethodGet,
			Path: "/tasks/{id}",
			Handler: h.GetTask,
		},
		{
			Method: http.MethodPatch,
			Path: "/tasks/{id}",
			Handler: h.PatchTask,
		},
		{
			Method: http.MethodDelete,
			Path: "/tasks/{id}",
			Handler: h.DeleteTask,
		},
	}
}
