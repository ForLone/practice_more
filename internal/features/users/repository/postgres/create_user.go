package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/ForLone/practice_more/internal/core/domain"
)

func (r *UsersRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
		INSERT INTO todoapp.users (full_name, phone_number) 
		VALUES ($1, $2)
		RETURNING id, version, full_name, phone_number;
	`
	row := r.pool.QueryRow(ctx, query, user.FullName, user.PhoneNumber)

	var userModel UserModel
	if err := userModel.Scan(row); err != nil{
		return domain.User{}, fmt.Errorf("scan error: %w", err)
	}
	userDomain:= userModel.modelToDomain()
	return userDomain, nil
}
