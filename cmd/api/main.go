package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/shreyasreddy45/olx-api/internal/config"
	"github.com/shreyasreddy45/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.HealthHandler)
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	err := srv.ListenAndServe()
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
