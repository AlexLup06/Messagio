package repository

import (
	"context"

	"messaging-app/services/auth/backend/domain"
)

type SessionStorage interface {
	CreateSession(ctx context.Context, session domain.Session) error
	DeleteSession(ctx context.Context, sessionId string) error
	GetSessionById(ctx context.Context, sessionId string) (domain.Session, error)
	GetSessionByUserId(ctx context.Context, sessionId string) (domain.Session, error)
	RevokeSession(ctx context.Context, sessionId string) error
	RevokeAllSessions(ctx context.Context, userId string) error
	ValidateRefreshToken(ctx context.Context, hashedRefreshToken string, userId string) (bool, error)
}
