package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/tulioperdigao/case-ai-usage-tracker/api/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "pong")
	})
	mux.HandleFunc("POST /events", handler.CreateEvent)

	log.Println("API running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
