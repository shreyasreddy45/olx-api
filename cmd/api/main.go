package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/shreyasreddy45/olx-api/internal/config"
	"github.com/shreyasreddy45/olx-api/internal/db"
	"github.com/shreyasreddy45/olx-api/internal/handlers"
	"github.com/shreyasreddy45/olx-api/internal/middleware"
)

func main() {
	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		panic(fmt.Sprintf("Error connecting to database: %v", err))
	}
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	})
	logger := slog.New(jsonHandler)
	slog.SetDefault(logger)
	fmt.Println("Connected to database successfully")
	fmt.Println("starting server on port", cfg.Port)

	ls := handlers.NewListingHandler(db, logger)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.HealthHandler)
	mux.HandleFunc("GET /listings", ls.List)
	mux.HandleFunc("DELETE /listings/{id}", ls.Delete)
	mux.HandleFunc("POST /listings", ls.Create)

	handler := middleware.RequestId(mux)
	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	err1 := srv.ListenAndServe()
	if err1 != nil {
		fmt.Println("Error starting server:", err1)
	}
}
