package users_service

import (
	"context"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
	core_errors "github.com/ForLone/practice_more/internal/core/errors"
)


func (s *UsersService)GetUser(
	ctx context.Context,
	id int,
)(domain.User, error){
	if id < 0 {
		return domain.User{}, fmt.Errorf("id must not be negative: %w", core_errors.ErrInvalidArgument)
	}
	user, err := s.usersRepository.GetUser(ctx, id)
	if err != nil{
		return domain.User{}, fmt.Errorf("get user from repository: %w", err)
	}
	return user, nil
}