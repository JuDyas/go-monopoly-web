package main

import (
	"context"
	"log"

	"github.com/JuDyas/go-monopoly-web/backend/config"
	"github.com/JuDyas/go-monopoly-web/backend/internal/database"
	"github.com/JuDyas/go-monopoly-web/backend/internal/routes"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type App struct {
	Router *echo.Echo
	DB     *pgxpool.Pool
}

func (a *App) Run(envs *config.Envs) error {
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
	)
	if err != nil {
		return err
	}
	a.DB = pool

	routes.SetupRoutes(a.Router, *envs)

	return nil
}

func main() {
	var (
		envs = config.LoadEnvs()
		a    = &App{}
	)

	err := a.Run(envs)
	if err != nil {
		log.Fatalf("Error Initializing app: %s", err)
	}
	defer a.DB.Close()

	err = a.Router.Start(":" + envs.ApiPort)
	if err != nil {
		log.Printf("Error starting server: %s", err)
	}
}
