package main

import (
	"TodoAPI/src"
	"TodoAPI/src/config"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using process environment")
	}

	settings, err := config.LoadSettings()
	if err != nil {
		log.Fatal(err)
	}

	app, err := src.App(settings)
	if err != nil {
		log.Fatal(err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Server is running on http://localhost%s", settings.Port)
		serverErrors <- app.Listen(settings.Port)
	}()

	select {
	case err := <-serverErrors:
		log.Printf("Server stopped: %v", err)
	case <-stop:
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("Failed to shut down HTTP server: %v", err)
	}
	if err := config.DisconnectDB(ctx); err != nil {
		log.Printf("Failed to disconnect from MongoDB: %v", err)
	}
}
