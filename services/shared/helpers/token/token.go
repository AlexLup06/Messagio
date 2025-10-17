package token

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

const TTLAccessToken int = 15
const TTLRefreshToken int = 20160

type CustomClaims[T any] struct {
	Extra T `json:"extra"`
	jwt.RegisteredClaims
}

func GenerateJWT[T any](secretKey []byte, customPayload T, ttlMinutes int) (string, CustomClaims[T], error) {
	exp := time.Now().Add(time.Duration(ttlMinutes) * time.Minute)

	claims := CustomClaims[T]{
		Extra: customPayload,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(secretKey)
	if err != nil {
		return "", CustomClaims[T]{}, err
	}

	return signedToken, claims, nil
}

func ParseJWT[T any](secretKey []byte, tokenString string) (*CustomClaims[T], error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims[T]{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*CustomClaims[T])
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
