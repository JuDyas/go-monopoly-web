package routes

import (
	"github.com/JuDyas/go-monopoly-web/backend/config"
	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, envs config.Envs) {
	var v1 = e.Group("/api/v1")

	v1.GET("/ping", func(c echo.Context) error {
		return c.String(200, "pong")
	})
}
