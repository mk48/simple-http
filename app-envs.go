package main

import (
	"log/slog"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type AppENV struct {
	Env              string `env:"ENV,notEmpty"`
	ConnectionString string `env:"CONNECTION_STR,notEmpty"`
	DbPass           string `env:"DB_PASS,notEmpty"`
}

func ReadAppENVs(log *slog.Logger) AppENV {
	cfg := AppENV{}

	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		//normally .env file is not available in production (that will be set by CI/CD), so we can avoid this error
		log.Info("Error loading .env file. Using system's environment variables")
	}

	//Read environment variables
	if err := env.Parse(&cfg); err != nil {
		log.Error("Error in parsing environment variables", "err", err)
		os.Exit(1)
	}

	return cfg
}
