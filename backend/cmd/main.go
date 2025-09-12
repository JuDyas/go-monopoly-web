package main

import (
	"log"

	"github.com/JuDyas/go-monopoly-web/backend/config"
	"github.com/JuDyas/go-monopoly-web/backend/internal/routes"
	"github.com/labstack/echo/v4"
)

type App struct {
	Router *echo.Echo
}

func (a *App) Run(envs *config.Envs) {
	a.Router = echo.New()
	routes.SetupRoutes(a.Router, *envs)
}

func main() {
	var (
		envs = config.LoadEnvs()
		a    = &App{}
	)

	a.Run(envs)
	err := a.Router.Start(":" + envs.Port)
	if err != nil {
		log.Printf("Error starting server: %s", err)
	}
}
