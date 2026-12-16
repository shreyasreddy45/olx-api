package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/shreyasreddy45/olx-api/internal/config"
	"github.com/shreyasreddy45/olx-api/internal/db"
	"github.com/shreyasreddy45/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()
	_, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		panic(fmt.Sprintf("Error connecting to database: %v", err))
	}
	fmt.Println("Connected to database successfully")
	fmt.Println("starting server on port", cfg.Port)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.HealthHandler)
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	err1 := srv.ListenAndServe()
	if err1 != nil {
		fmt.Println("Error starting server:", err1)
	}
}
