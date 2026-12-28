package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/suber66/ap_1_assignment_2/internal/server"
	"github.com/suber66/ap_1_assignment_2/internal/store"
	"github.com/suber66/ap_1_assignment_2/internal/worker"
)

func main() {
	var req atomic.Int64
	store := store.New()
	server := server.New(store, &req)

	var wg sync.WaitGroup
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	wg.Add(1)
	worker.Worker(&wg, ctx, store, &req)

	go func() {
		fmt.Println("Server running on http://localhost:8080/")
		http.ListenAndServe(":8080", server)
	}()

	<-ctx.Done()
	wg.Wait()
	fmt.Println("Stopped")
}
