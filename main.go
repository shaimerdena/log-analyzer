package main

import (
	"context"
	"errors"
	"log"
	"log-analyzer/internal/httpapi"
	"log-analyzer/internal/task"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	manager := task.NewTaskManager()
	handler := httpapi.NewHandler(manager)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", handler.PostTask)
	mux.HandleFunc("GET /tasks/{id}", handler.GetTask)
	mux.HandleFunc("POST /tasks/{id}/cancel", handler.CancelTask)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		log.Println("HTTP server listening on :8080")
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
		return
	case <-signalCtx.Done():
		log.Println("Shutdown signal received")
	}

	stop()

	httpCtx, cancelHTTP := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelHTTP()

	if err := server.Shutdown(httpCtx); err != nil {
		log.Printf("HTTP graceful shutdown failed: %v", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Printf("HTTP force close failed: %v", closeErr)
		}
	}

	log.Println("HTTP server stopped")

	workerDone := make(chan struct{})

	go func() {
		manager.Shutdown()
		close(workerDone)
	}()

	workerCtx, cancelWorkers := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancelWorkers()

	select {
	case <-workerDone:
		log.Println("Worker pool stopped")

	case <-workerCtx.Done():
		log.Printf("Worker pool shutdown timed out: %v", workerCtx.Err())
	}

	log.Println("Application shutdown complete")
}
