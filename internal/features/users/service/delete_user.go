package users_service

import (
	"context"
	"fmt"

	core_errors "github.com/ForLone/practice_more/internal/core/errors"
)

func (s *UsersService) DeleteUser(
	ctx context.Context,
	id int,
) error {
	if id < 0 {
		return fmt.Errorf("id must not be negative: %w", core_errors.ErrInvalidArgument)
	}
	err := s.usersRepository.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user from repository: %w", err)
	}
	return nil
}
