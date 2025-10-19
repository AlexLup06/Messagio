package service

import (
	"context"

	"messaging-app/services/auth/backend/domain"
	"messaging-app/services/auth/backend/repository"
	"messaging-app/services/shared/dto"
)

type UserService struct {
	userStorage repository.UserStorage
}

func NewUserService(userDb repository.UserStorage) *UserService {
	return &UserService{userStorage: userDb}
}

type SignUpWithEmailRequest struct {
	Email    string `form:"email" binding:"required,email"`
	Password string `form:"password" binding:"required"`
	Username string `form:"username" binding:"required"`
}

type SignInWithGoogle struct {
	IdToken   string `form:"credential"`
	CSRFToken string `form:"g_csrf_token"`
}

func (u *UserService) CreateUser(ctx context.Context, email, name string) (dto.UserDTO, error) {
	user := domain.User{
		Username: name,
		Email:    &email,
	}

	createdUser, err := u.userStorage.CreateUser(ctx, user)
	if err != nil {
		return dto.UserDTO{}, err
	}

	userInfo := dto.UserDTO{
		UserId:   createdUser.ID,
		Username: createdUser.Username,
		Email:    *createdUser.Email,
	}

	return userInfo, nil
}

func (u *UserService) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := u.userStorage.GetUserByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (u *UserService) GetUserById(ctx context.Context, userId string) (domain.User, error) {
	user, err := u.userStorage.GetUserById(ctx, userId)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (u *UserService) GetUserByUsername(ctx context.Context, userId string) (domain.User, error) {
	user, err := u.userStorage.GetUserByUsername(ctx, userId)
	if err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (u *UserService) GetUsersByIds(ctx context.Context, userIds []string) ([]domain.User, error) {
	users, err := u.userStorage.GetUsersByIds(ctx, userIds)
	if err != nil {
		return []domain.User{}, err
	}
	return users, nil
}

func (u *UserService) UpdateUserEmail(ctx context.Context, userId, email string) error {
	err := u.userStorage.UpdateUserEmail(ctx, userId, email)
	if err != nil {
		return err
	}
	return nil
}
