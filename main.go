package main

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"

	"github.com/suber66/ap_1_assignment_2/internal/server"
	"github.com/suber66/ap_1_assignment_2/internal/store"
	"github.com/suber66/ap_1_assignment_2/internal/worker"
)

func main() {
	var req atomic.Int64
	store := store.New()
	server := server.New(store, &req)

	ctx := context.Background()
	worker.Worker(ctx, store, &req)

	go func() {
		fmt.Println("Server running on http://localhost:8080/")
		http.ListenAndServe(":8080", server)
	}()

	<-ctx.Done()
	fmt.Println("Stopped")
}
