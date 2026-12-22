package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_request "github.com/ForLone/practice_more/internal/core/transport/http/request"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

func (h *TaskHTTPHandler) GetTasks(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userID, limit, offset, err := getUserIDLimitOffsetQueryParams(r)
	if err != nil{
		responseHandler.ErrorResponse(err, "failed to get user_id/limit/offset query params")
		return
	}

	tasksDomains, err := h.tasksService.GetTasks(ctx, userID, limit, offset)
	if err != nil{
		responseHandler.ErrorResponse(
			err,
			"failed to get tasks",
		)
		return
	}
	response := GetTasksResponse(taskDTOFromDomains(tasksDomains))
	responseHandler.JsonResponse(response, http.StatusOK)
}


func getUserIDLimitOffsetQueryParams(r *http.Request) (*int, *int, *int, error) {
	const (
		userIDQueryParamKey = "user_id"
		limitQueryParamKey = "limit"
		offsetQueryParamKey = "offset"
	)
	userID, err := core_http_request.GetIntParams(r, userIDQueryParamKey)
	if err != nil{
		return nil, nil, nil, fmt.Errorf("get 'user_id' query params: %w", err)
	}
	limit, err := core_http_request.GetIntParams(r, limitQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'limit' query params: %w", err)
	}
	offset, err := core_http_request.GetIntParams(r, offsetQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'offset' query params: %w", err)
	}
	return userID, limit, offset, nil
}
