package middleware

import (
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func Logger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			reqID := c.Request().Header.Get("X-Request-ID")
			if reqID == "" {
				reqID = uuid.New().String()
				c.Request().Header.Set("X-Request-ID", reqID)
			}

			logger.Debug("request started",
				slog.String("request_id", reqID),
				slog.String("method", c.Request().Method),
				slog.String("path", c.Request().URL.Path),
				slog.String("remote_ip", c.RealIP()),
			)

			err := next(c)

			latency := time.Since(start)
			status := c.Response().Status

			if err != nil || status >= 500 {
				logger.Info("request failed",
					slog.String("request_id", reqID),
					slog.String("method", c.Request().Method),
					slog.String("path", c.Request().URL.Path),
					slog.String("remote_ip", c.RealIP()),
					slog.Int("status", status),
					slog.Duration("latency", time.Duration(latency.Milliseconds())),
					slog.Any("error", err),
				)
			} else if status >= 400 {
				logger.Warn("client error",
					slog.String("request_id", reqID),
					slog.String("method", c.Request().Method),
					slog.String("path", c.Request().URL.Path),
					slog.String("remote_ip", c.RealIP()),
					slog.Int("status", status),
					slog.Duration("latency", time.Duration(latency.Milliseconds())),
					slog.Any("error", err),
				)
			}

			return err
		}
	}
}
