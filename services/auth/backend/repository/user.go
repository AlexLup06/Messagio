package repository

import (
	"context"

	"messaging-app/services/auth/backend/domain"
)

// type UpdateUser struct {
// 	username *string
// 	password *string
// }

type CreateUserMethod struct {
	Method string
}

var (
	METHOD_EMAIL  = CreateUserMethod{Method: "email"}
	METHOD_APPLE  = CreateUserMethod{Method: "apple"}
	METHOD_GOOGLE = CreateUserMethod{Method: "google"}
)

type UserStorage interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	DeleteUser(ctx context.Context, id string) error
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
	GetUserById(ctx context.Context, userId string) (domain.User, error)
	GetUserByUsername(ctx context.Context, username string) (domain.User, error)
	GetUsersByIds(ctx context.Context, userIds []string) ([]domain.User, error)
	UpdateUserEmail(ctx context.Context, userId, email string) error
}
