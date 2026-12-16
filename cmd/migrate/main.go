package main

import (
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/golang-migrate/migrate/v4/source/github"
	"github.com/shreyasreddy45/olx-api/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a command: migrate")
	}
	m, err := migrate.New(
		"file://migrations",
		config.MustLoad().DatabaseURL)

	switch os.Args[1] {
	case "up":
		if err != nil {
			log.Fatal(err)
		}
	case "down":
		err := m.Down()
		if err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatal("Invalid command. Please use 'up' or 'down'")
	}
}
