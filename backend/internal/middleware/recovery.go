package middleware

import (
	"log/slog"

	"github.com/labstack/echo/v4"
)

func Recovery(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered",
						slog.Any("err", err),
						slog.String("request_id", c.Request().Header.Get("X-Request-ID")),
						slog.String("path", c.Request().URL.Path),
					)

					c.JSON(500, echo.Map{
						"error": "Internal Server Error",
					})
				}
			}()

			return next(c)
		}
	}
}
