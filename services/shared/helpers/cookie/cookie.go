package cookie

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func SetCookie(ctx *gin.Context, token string, name string, ttl int, rememberUser bool) {
	maxAge := 0
	if rememberUser {
		maxAge = int(ttl) * 60
	}
	cookie := &http.Cookie{
		Name:     name,
		Value:    token,
		MaxAge:   maxAge,
		Secure:   false,                // Cookie sent over HTTPS only
		HttpOnly: true,                 // Prevents JavaScript access
		SameSite: http.SameSiteLaxMode, // 🔒 Use Strict, Lax, or None
		Path:     "/",
	}
	http.SetCookie(ctx.Writer, cookie)
}

func DeleteCookie(ctx *gin.Context, name string) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    "",
		Expires:  time.Now(),
		MaxAge:   -1,
		Secure:   false,                   // Cookie sent over HTTPS only
		HttpOnly: true,                    // Prevents JavaScript access
		SameSite: http.SameSiteStrictMode, // 🔒 Use Strict, Lax, or None
		Path:     "/",
	}

	http.SetCookie(ctx.Writer, cookie)
}
func DecodeFromCookieValue[T any](cookieVal string) (T, error) {
	var result T

	decoded, err := base64.StdEncoding.DecodeString(cookieVal)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("base64 decode failed: %w", err)
	}

	err = json.Unmarshal(decoded, &result)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("json unmarshal failed: %w", err)
	}

	return result, nil
}

func EncodeToCookieValue[T any](v T) (string, error) {
	jsonStr, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(jsonStr), nil
}

func HasAuthCookies(c *gin.Context) bool {
	_, accessErr := c.Cookie("access_cookie")
	_, refreshErr := c.Cookie("refresh_cookie")

	// true if at least one cookie exists
	return accessErr == nil || refreshErr == nil
}
