package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func EnvReader() {
	debug, ok := os.LookupEnv("APP_DEBUG")
	if !ok {
		os.Setenv("APP_DEBUG", "true")
		debug = os.Getenv("APP_DEBUG")
	}

	parsedDebug, err := strconv.ParseBool(debug)
	if err != nil {
		log.Fatalf("Error parsing APP_DEBUG: %v", err)
	}

	if parsedDebug {
		dir, err := os.Getwd()
		if err != nil {
			log.Fatalf("Error getting current directory: %v", err)
		}

		if err := godotenv.Load(dir + "/.env"); err != nil {
			log.Fatalf("Error loading .env file: %v", err)
		}
	}
}
