package postgres

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect() (*gorm.DB, *string, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
		os.Getenv("POSTGRES_DATABASE"),
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
	)

	config := gorm.Config{}
	config.Logger = logger.Default.LogMode(logger.Info)

	db, err := gorm.Open(postgres.Open(dsn), &config)
	if err != nil {
		return nil, nil, err
	}

	// db.AutoMigrate(&example.Example{})

	return db, &dsn, nil
}
