package service

import (
	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/helpers/token"
)

type TokenService struct {
	jwtKey []byte
}

func NewTokenService(jwtKey []byte) *TokenService {
	return &TokenService{jwtKey: jwtKey}
}

func (t *TokenService) GenerateUserInfoJWT(userInfo dto.UserDTO, ttl int) (string, *token.CustomClaims[dto.UserDTO], error) {
	tokenString, token, err := token.GenerateJWT(t.jwtKey, userInfo, ttl)
	if err != nil {
		return "", nil, err
	}
	return tokenString, &token, nil
}

func (t *TokenService) ParseUserInfoJWT(tokenString string) (*token.CustomClaims[dto.UserDTO], error) {
	token, err := token.ParseJWT[dto.UserDTO](t.jwtKey, tokenString)
	if err != nil {
		return nil, err
	}
	return token, err
}
