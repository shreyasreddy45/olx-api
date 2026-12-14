package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	Env  string
}

func MustLoad() Config {
	godotenv.Load()
	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT environment variable is required")
	}
	if env := os.Getenv("ENV"); env == "" {
		panic("ENV environment variable is required")
	}
	return Config{
		Port: port,
		Env:  env,
	}
}
