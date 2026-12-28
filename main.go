package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/suber66/ap_1_assignment_2/internal/server"
	"github.com/suber66/ap_1_assignment_2/internal/store"
	"github.com/suber66/ap_1_assignment_2/internal/worker"
)

func main() {
	var req atomic.Int64
	store := store.New[string, string]()
	server := server.New(store, &req)

	var wg sync.WaitGroup
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	wg.Add(1)
	worker.Worker(&wg, ctx, store, &req)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: server,
	}

	go func() {
		fmt.Println("Server running on http://localhost:8080/")
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	fmt.Println("Stopping processes")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := httpServer.Shutdown(shutdownCtx)
	if err != nil {
		fmt.Println("HTTP server forced shutdown:", err)
	}

	wg.Wait()
	fmt.Println("Fully stopped")
}
