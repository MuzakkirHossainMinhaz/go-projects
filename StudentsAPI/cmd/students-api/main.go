package main

import (
	"StudentsAPI/internal/config"
	"StudentsAPI/internal/http/handlers/student"
	"StudentsAPI/internal/storage/sqlite"
	"context"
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
	router.HandleFunc("PUT /api/students/{id}", student.UpdateById(storage))
	router.HandleFunc("DELETE /api/students/{id}", student.DeleteById(storage))

	// setup server
	httpServer := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.HTTPServer.Host, cfg.HTTPServer.Port),
		Handler: router,
	}

	log.Printf("Starting server on %s:%d\n", cfg.HTTPServer.Host, cfg.HTTPServer.Port)

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		err := httpServer.ListenAndServe()
		if err != nil {
			log.Fatalf("Error starting server: %v", err)
		}
	}()

	<-done

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("Error shutting down server:", slog.String("error", err.Error()))
	}

	slog.Info("Server stopped gracefully")
}
