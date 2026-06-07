package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/JuDyas/go-monopoly-web/backend/config"
	"github.com/JuDyas/go-monopoly-web/backend/internal/auth"
	"github.com/JuDyas/go-monopoly-web/backend/internal/database"
	"github.com/JuDyas/go-monopoly-web/backend/internal/repository"
	"github.com/JuDyas/go-monopoly-web/backend/internal/routes"
	"github.com/JuDyas/go-monopoly-web/backend/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/lmittmann/tint"
)

type App struct {
	Router *echo.Echo
	DB     *pgxpool.Pool
	Logger *slog.Logger
}

func (a *App) Run(envs *config.Envs) error {
	a.Logger = loggerInit(*envs)
	a.Router = echo.New()

	pool, err := database.ConnectPool(
		context.Background(),
		envs.DBPoolMin,
		envs.DBPoolMax,
		envs.DBHost,
		envs.DBPort,
		envs.DBUser,
		envs.DBPass,
		envs.DBName,
		a.Logger,
	)
	if err != nil {
		return err
	}
	a.DB = pool

	jwtExpiry, err := time.ParseDuration(envs.JwtExpiry)
	if err != nil {
		a.Logger.Error("failed to parse jwt expiry", "error", err)
		os.Exit(1)
	}

	jwtManager := auth.NewJwtManager(envs.JwtSecret, jwtExpiry)
	userRepo := repository.NewUserRepository(a.DB, a.Logger)
	userService := service.NewUserService(userRepo, jwtManager, a.Logger)
	_ = userService
	routes.SetupRoutes(a.Router, *envs, jwtManager, a.Logger)

	return nil
}

func loggerInit(envs config.Envs) *slog.Logger {
	var logger *slog.Logger

	if envs.IsProd() {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
		return logger
	}

	logger = slog.New(tint.NewHandler(os.Stdout, &tint.Options{
		Level:      slog.LevelInfo,
		TimeFormat: time.TimeOnly,
	}))

	return logger
}

func main() {
	envs, err := config.LoadEnvs()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	a := &App{}
	if err := a.Run(envs); err != nil {
		slog.Error("failed to initialize app", "error", err)
		os.Exit(1)
	}
	defer a.DB.Close()

	a.Logger.Info("starting server", "port", envs.ApiPort)
	if err := a.Router.Start(":" + envs.ApiPort); err != nil {
		a.Logger.Error("server error", "error", err)
	}
}
