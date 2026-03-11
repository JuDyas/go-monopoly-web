package routes

import (
	"log/slog"

	"github.com/JuDyas/go-monopoly-web/backend/config"
	"github.com/JuDyas/go-monopoly-web/backend/internal/auth"
	"github.com/JuDyas/go-monopoly-web/backend/internal/middleware"
	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, envs config.Envs, jwtMgr *auth.JwtManager, logger *slog.Logger) {
	var v1 = e.Group("/api/v1")

	v1.Use(middleware.Jwt(jwtMgr))
	v1.Use(middleware.Logger(logger))
	v1.Use(middleware.Recovery(logger))
	v1.GET("/ping", func(c echo.Context) error {
		return c.String(200, "pong")
	})
}
