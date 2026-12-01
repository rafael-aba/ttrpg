package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)

	log.Fatal(http.ListenAndServe(":8085", mux))
}
