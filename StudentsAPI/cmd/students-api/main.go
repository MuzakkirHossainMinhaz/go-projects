package main

import (
	"StudentsAPI/internal/config"
	"StudentsAPI/internal/http/handlers/student"
	"StudentsAPI/internal/storage/sqlite"
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// load configuration
	cfg := config.MustLoadConfig()

	// setup database storage
	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatalf("Error setting up database storage: %v", err)
	}
	defer func() {
		if err := storage.Db.Close(); err != nil {
			slog.Error("Error closing database storage", slog.String("error", err.Error()))
		}
	}()
	slog.Info("Database storage setup successfully")

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to the Students API!"))
	})

	// setup student handler
	router.HandleFunc("POST /api/students", student.Create(storage))
	router.HandleFunc("GET /api/students", student.GetAll(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
	router.HandleFunc("PATCH /api/students/{id}", student.UpdateById(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteById(storage))

	// setup server
	httpServer := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.HTTPServer.Host, cfg.HTTPServer.Port),
		Handler: router,
	}

	log.Printf("Starting server on %s:%d\n", cfg.HTTPServer.Host, cfg.HTTPServer.Port)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case <-done:
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server stopped unexpectedly", slog.String("error", err.Error()))
		}
		return
	}

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("Error shutting down server:", slog.String("error", err.Error()))
		if closeErr := httpServer.Close(); closeErr != nil {
			slog.Error("Error closing HTTP server", slog.String("error", closeErr.Error()))
		}
		return
	}

	slog.Info("Server stopped gracefully")
}
