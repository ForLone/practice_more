package users_transport_http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_logger "github.com/ForLone/practice_more/internal/core/logger"
	core_http_response "github.com/ForLone/practice_more/internal/core/transport/http/response"
	core_http_types "github.com/ForLone/practice_more/internal/core/transport/http/types"
	core_http_utils "github.com/ForLone/practice_more/internal/core/transport/http/utils"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number"`
}

func (r *PatchUserRequest) Validate() error{
	if r.FullName.Set{
		if r.FullName.Value == nil{
			return fmt.Errorf("FullName can't be null")
		}

		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 100{
			return fmt.Errorf("FullName must be between 3 and 100 symbols")
		}
	}
	if r.PhoneNumber.Set{
		if r.PhoneNumber.Value != nil{
			phoneNumLen := len([]rune(*r.PhoneNumber.Value))
			if phoneNumLen < 10 || phoneNumLen > 15{
				return fmt.Errorf("'PhoneNumber' must be between 10 and 15")
			}
			if !strings.HasPrefix(*r.PhoneNumber.Value, "+"){
				return fmt.Errorf("'PhoneNumber' must start with symbol '+'")
			}
		}
	}
	return nil
}

type PatchUserResponse UserDTOResponse

func (h *UsersHttpHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	id, err := core_http_utils.GetIntPathValues(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get UserID path value")
		return
	}

	var patchStruct PatchUserRequest
	if err := json.NewDecoder(r.Body).Decode(&patchStruct); err != nil {
		responseHandler.ErrorResponse(err, "failed to Decode and validate HTTP request")
	}
	userPatch := UserPatchFromRequest(patchStruct)


	userDomain, err := h.usersService.PatchUser(ctx, id, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to patch user",
		)
		return
	}
	usersDTO := PatchUserResponse(userDTOFromDomain(userDomain))
	responseHandler.JsonResponse(usersDTO, http.StatusOK)

}

func UserPatchFromRequest(r PatchUserRequest) domain.UserPatch {
	return domain.UserPatch{
		FullName:    r.FullName.ToDomain(),
		PhoneNumber: r.PhoneNumber.ToDomain(),
	}
}
