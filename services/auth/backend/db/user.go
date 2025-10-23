package db

import (
	"context"

	"messaging-app/services/auth/backend/domain"
	"messaging-app/services/auth/backend/repository"
	customErrors "messaging-app/services/shared/helpers/errors"
)

type userDb struct{}

func NewUserDb() repository.UserStorage {
	return &userDb{}
}

func (u *userDb) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.User{}, err
	}

	var existingUser domain.User
	err = db.Model(domain.User{}).Where("LOWER(email) = LOWER(?)", user.Email).First(&existingUser).Error

	if err == nil {
		return existingUser, customErrors.ErrEmailExists
	}

	var existingUserUsername domain.User
	err = db.Model(domain.User{}).Where("username = ?", user.Username).First(&existingUserUsername).Error

	if err == nil {
		return existingUser, customErrors.ErrEmailExists
	}

	err = db.Model(domain.User{}).Create(&user).Error

	if err != nil {
		if customErrors.IsUniqueConstraintViolationError(err) {
			return domain.User{}, customErrors.ErrUserWithAuthProviderExist
		}
		return domain.User{}, err
	}

	return user, nil
}

func (u *userDb) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.User{}, err
	}

	var existingUser domain.User
	err = db.Model(domain.User{}).Where("LOWER(email) = LOWER(?)", email).First(&existingUser).Error

	if err != nil {
		return existingUser, customErrors.ErrUserDoesNotExist
	}
	return existingUser, nil
}

func (u *userDb) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.User{}, err
	}

	var existingUser domain.User
	err = db.Model(domain.User{}).Where("username = ?", username).First(&existingUser).Error

	if err != nil {
		return existingUser, customErrors.ErrUserDoesNotExist
	}
	return existingUser, nil
}

func (u *userDb) GetUsersByIds(ctx context.Context, userIds []string) ([]domain.User, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return nil, err
	}

	if len(userIds) == 0 {
		return []domain.User{}, nil
	}

	var users []domain.User
	err = db.Model(domain.User{}).
		Where("id IN ?", userIds).
		Find(&users).Error

	if err != nil {
		return nil, err
	}

	return users, nil
}

func (u *userDb) GetUserById(ctx context.Context, userId string) (domain.User, error) {
	db, err := getContextDb(ctx)
	if err != nil {
		return domain.User{}, err
	}

	var existingUser domain.User
	err = db.Model(domain.User{}).Where("id = ?", userId).First(&existingUser).Error

	if err != nil {
		return existingUser, customErrors.ErrUserDoesNotExist
	}
	return existingUser, nil
}

func (u *userDb) DeleteUser(ctx context.Context, id string) error {
	return nil
}

func (u *userDb) UpdateUserEmail(ctx context.Context, userId, email string) error {
	db, err := getContextDb(ctx)
	if err != nil {
		return err
	}
	err = db.Model(&domain.User{}).Where("id = ?", userId).Update("email", email).Error
	if err != nil {
		return err
	}

	return nil
}
