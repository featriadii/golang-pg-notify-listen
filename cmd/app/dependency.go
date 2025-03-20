package app

import (
	"notify-listener/internal/infrastucture/database/postgres"
	"os"

	"github.com/gofiber/fiber/v2"
)

type depencency struct {
	App *fiber.App
}

func NewDependency(app *fiber.App) *depencency {
	return &depencency{
		App: app,
	}
}

func (dp *depencency) Initialize() {
	_, dsn, err := postgres.Connect()
	if err != nil {
		panic(err)
	}

	go postgres.StartListening(*dsn)
}

func (dp *depencency) Run() error {
	return dp.App.Listen(":" + os.Getenv("APP_PORT"))
}

func (dp *depencency) Stop() error {
	return dp.App.Shutdown()
}
