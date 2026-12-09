package users_transport_http


import (
	"net/http"

	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
	core_http_utils "github.com/ForLone/practice_more/internal/core/transport/http/utils"
)

type GetUserResponse UserDTOResponse

func (h *UsersHttpHandler) GetUser(w http.ResponseWriter, r *http.Request){
	ctx:=r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	id, err := core_http_utils.GetIntPathValues(r, "id")
	if err != nil{
		responseHandler.ErrorResponse(err, "failed to get UserID path value")
		return
	}
	userDomain, err := h.usersService.GetUser(ctx, id)
	if err != nil{
		responseHandler.ErrorResponse(
			err,
			"failed to get user",
		)
		return
	}
	usersDTO := GetUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JsonResponse(usersDTO, http.StatusOK)

}

