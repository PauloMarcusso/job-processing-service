package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/paulomarcusso/internal/http"
	"github.com/paulomarcusso/internal/storage"
	"github.com/paulomarcusso/internal/worker"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("App subiu!")
	store := storage.NewInMemoryStore()
	pool := worker.NewPool(store, 5)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool.Start(ctx)

	router := http.NewRouter(store, pool)

	srvErr := make(chan error, 1)
	go func() {
		log.Printf("starting job-service on port: %s", port)
		srvErr <- router.Run(":" + port)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-quit:
		log.Println("shutting down gracefully...")
		cancel()
	case err := <-srvErr:
		log.Fatalf("server error: %v", err)
	}
}