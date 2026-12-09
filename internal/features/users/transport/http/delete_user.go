package users_transport_http


import (
	"net/http"

	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
	core_http_utils "github.com/ForLone/practice_more/internal/core/transport/http/utils"
)


func (h *UsersHttpHandler) DeleteUser(w http.ResponseWriter, r *http.Request){
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	id, err := core_http_utils.GetIntPathValues(r, "id")
	if err != nil{
		responseHandler.ErrorResponse(err, "failed to delete UserID path value")
		return
	}
	
	if err := h.usersService.DeleteUser(ctx, id); err != nil{
		responseHandler.ErrorResponse(
			err,
			"failed to delete user",
		)
		return
	}
	responseHandler.NoContentResponse()

}

