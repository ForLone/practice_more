package users_service

import (
	"context"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
)


func (s *UsersService)PatchUser(
	ctx context.Context,
	id int,
	patch domain.UserPatch,
)(domain.User, error){
	user, err:= s.usersRepository.GetUser(ctx, id)
	if err != nil{
		return  domain.User{}, fmt.Errorf("get user: %w", err)
	}
	if err := user.Patch(patch); err != nil{
		return domain.User{}, fmt.Errorf("apply user patch: %w", err)
	}
	patchedUser, err := s.usersRepository.PatchUser(ctx, id, user)
	if err != nil{
		return domain.User{}, fmt.Errorf("patch user from repository: %w", err)
	}
	return patchedUser, nil
}