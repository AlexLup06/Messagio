package service

import (
	"context"
	"fmt"
	"time"

	"messaging-app/services/auth/backend/domain"
	"messaging-app/services/auth/backend/repository"
	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/helpers/passwords"
	"messaging-app/services/shared/helpers/token"
	sharedService "messaging-app/services/shared/service"
)

type SessionService struct {
	sessionStorage repository.SessionStorage
	tokenService   *sharedService.TokenService
}

func NewSessionService(sessionStorage repository.SessionStorage, tokenService *sharedService.TokenService) *SessionService {
	return &SessionService{sessionStorage: sessionStorage, tokenService: tokenService}
}

// Only called in Login or Signup
func (s *SessionService) CreateRefreshToken(ctx context.Context, userInfo dto.UserDTO) (string, error) {
	refreshTokenString, refreshToken, err := s.tokenService.GenerateUserInfoJWT(userInfo, token.TTLRefreshToken)
	if err != nil {
		return "", err
	}

	hashedToken := passwords.HashToken(refreshTokenString)

	session := domain.Session{
		UserID:       userInfo.UserId,
		RefreshToken: hashedToken,
		IssuedAt:     refreshToken.IssuedAt.Time,
		ExpiresAt:    refreshToken.ExpiresAt.Time,
		Revoked:      false,
		UserAgent:    "",
	}

	// revoke all sessions, even the active one, because we are getting a new session
	err = s.RevokeAllSessions(ctx, userInfo.UserId)
	if err != nil {
		return "", err
	}

	err = s.sessionStorage.CreateSession(ctx, session)
	if err != nil {
		return "", err
	}

	return refreshTokenString, nil
}

func (s *SessionService) CreateAccessToken(ctx context.Context, userInfo dto.UserDTO) (string, error) {
	accessTokenString, _, err := s.tokenService.GenerateUserInfoJWT(userInfo, token.TTLAccessToken)
	if err != nil {
		return "", err
	}
	return accessTokenString, nil
}

func (s *SessionService) VerifyRefreshToken(ctx context.Context, refreshTokenString string) (bool, dto.UserDTO, error) {
	refreshToken, err := s.tokenService.ParseUserInfoJWT(refreshTokenString)
	if err != nil {
		return false, dto.UserDTO{}, err
	}
	hashedRefreshToken := passwords.HashToken(refreshTokenString)

	isValid, err := s.sessionStorage.ValidateRefreshToken(ctx, hashedRefreshToken, refreshToken.Extra.UserId)
	if err != nil {
		return false, dto.UserDTO{}, err
	}

	userInfo := dto.UserDTO{
		UserId:   refreshToken.Extra.UserId,
		Username: refreshToken.Extra.Username,
		Email:    refreshToken.Extra.Email,
	}
	return isValid, userInfo, nil
}

func (s *SessionService) VerfiyUserSession(ctx context.Context, userId string) error {
	session, err := s.sessionStorage.GetSessionByUserId(ctx, userId)
	if err != nil {
		return err
	}

	if session.IsExpired() {
		err := s.sessionStorage.RevokeSession(ctx, session.ID)
		if err != nil {
			return err
		}
		return fmt.Errorf("Refresh Token is expired. Need to login again")
	}
	return nil
}

func (s *SessionService) VerifyAccessToken(ctx context.Context, accessTokenString string) (bool, dto.UserDTO, error) {
	accessToken, err := s.tokenService.ParseUserInfoJWT(accessTokenString)
	if err != nil {
		return false, dto.UserDTO{}, err
	}

	isValid := accessToken.VerifyExpiresAt(time.Now(), true)

	return isValid, accessToken.Extra, nil
}

func (s *SessionService) GetSessionById(ctx context.Context, id string) (domain.Session, error) {
	session, err := s.sessionStorage.GetSessionById(ctx, id)
	if err != nil {
		return domain.Session{}, nil
	}
	return session, nil
}

func (s *SessionService) RevokeAllSessions(ctx context.Context, userId string) error {
	// revoke all sessions, even the active one, because we are getting a new session
	err := s.sessionStorage.RevokeAllSessions(ctx, userId)
	if err != nil {
		return err
	}
	return nil
}

func (s *SessionService) ParseUserInfo(refreshTokenString string) (dto.UserDTO, error) {
	token, err := s.tokenService.ParseUserInfoJWT(refreshTokenString)
	return token.Extra, err
}
