package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Glenrejeki/devcard-qr/backend/internal/handler"
	"github.com/Glenrejeki/devcard-qr/backend/internal/realtime"
	"github.com/Glenrejeki/devcard-qr/backend/internal/store"
)

func main() {
	port := getEnv("PORT", "8080")
	dbPath := getEnv("DB_PATH", "./data/devcard.db")
	staticDir := getEnv("STATIC_DIR", "")
	version := getEnv("APP_VERSION", "1.0.0")

	cardStore, err := store.New(dbPath)
	if err != nil {
		log.Fatalf("failed to initialize sqlite database: %v", err)
	}
	defer func() {
		if err := cardStore.Close(); err != nil {
			log.Printf("error closing sqlite database: %v", err)
		}
	}()

	hub := realtime.NewHub()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler.New(cardStore, hub, staticDir, version),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("DevCard QR backend listening on http://localhost:%s (db=%q, static=%q)", port, dbPath, staticDir)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down DevCard QR server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
