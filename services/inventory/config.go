package main

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseURL string
}

func LoadConfig() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is empty")
	}

	return Config{DatabaseURL: databaseURL}, nil
}
