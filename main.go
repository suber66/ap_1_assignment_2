package main

import (
	"fmt"
	"net/http"

	"github.com/suber66/ap_1_assignment_2/internal/server"
	"github.com/suber66/ap_1_assignment_2/internal/store"
)

func main() {
	store := store.New()
	server := server.New(store)

	fmt.Println("Server running on http://localhost:8080/")
	http.ListenAndServe(":8080", server)
}
