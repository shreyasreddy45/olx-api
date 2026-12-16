package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Env         string
	DatabaseURL string
}

func MustLoad() Config {
	godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT environment variable is required")
	}
	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV environment variable is required")
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		panic("DATABASE_URL environment variable is required")
	}
	return Config{
		Port:        port,
		Env:         env,
		DatabaseURL: databaseURL,
	}
}
