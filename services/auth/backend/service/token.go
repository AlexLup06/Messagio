package service

import "messaging-app/auth/backend/helpers/token"

type TokenService struct {
	jwtKey []byte
}

func NewTokenService(jwtKey []byte) *TokenService {
	return &TokenService{jwtKey: jwtKey}
}

func (t *TokenService) GenerateUserInfoJWT(userInfo UserInfo, ttl int) (string, *token.CustomClaims[UserInfo], error) {
	tokenString, token, err := token.GenerateJWT(t.jwtKey, userInfo, ttl)
	if err != nil {
		return "", nil, err
	}
	return tokenString, &token, nil
}

func (t *TokenService) ParseUserInfoJWT(tokenString string) (*token.CustomClaims[UserInfo], error) {
	token, err := token.ParseJWT[UserInfo](t.jwtKey, tokenString)
	if err != nil {
		return nil, err
	}
	return token, err
}
