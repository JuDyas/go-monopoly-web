package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/JuDyas/go-monopoly-web/backend/internal/auth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

const prefix = "Bearer "

func Jwt(jwtMgr *auth.JwtManager) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, prefix) {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid or missing token")
			}

			tokenString := strings.TrimPrefix(header, prefix)
			claims, err := jwtMgr.Verify(tokenString)
			if err != nil {
				if errors.Is(err, jwt.ErrSignatureInvalid) {
					return echo.NewHTTPError(http.StatusUnauthorized, "invalid token")
				}

				return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
			}

			c.Set("user_id", claims.UserId)
			c.Set("username", claims.Username)

			return next(c)
		}
	}
}
