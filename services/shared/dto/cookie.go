package dto

type CookieType struct {
	Type string
}

func (t *CookieType) IsRefreshToken() bool {
	return t.Type == "refresh_token"
}
func (t *CookieType) IsAccessToken() bool {
	return t.Type == "access_token"
}

type TokenType struct {
	Type string
}

func (t *TokenType) IsRefreshToken() bool {
	return t.Type == "refresh_token"
}
func (t *TokenType) IsAccessToken() bool {
	return t.Type == "access_token"
}

var (
	REFRESH_TOKEN      = TokenType{Type: "refresh_token"}
	ACCESS_TOKEN       = TokenType{Type: "access_token"}
	VERIFICATION_TOKEN = TokenType{Type: "verification_token"}

	REFRESH_COOKIE      = CookieType{Type: "refresh_cookie"}
	ACCESS_COOKIE       = CookieType{Type: "access_cookie"}
	VERIFICATION_COOKIE = TokenType{Type: "verification_cookie"}
)
