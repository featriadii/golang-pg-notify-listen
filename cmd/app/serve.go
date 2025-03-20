package app

import (
	"notify-listener/pkg/config"

	"github.com/gofiber/fiber/v2"
)

func Serve() {
	// env
	config.EnvReader()

	// fiber
	app := fiber.New()

	// dependency
	depencency := NewDependency(app)
	depencency.Initialize()

	if err := depencency.Run(); err != nil {
		panic(err)
	}
}
