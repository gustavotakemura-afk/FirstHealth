package main

import (
	"net/http"
	"quinto_projeto/handlers"
)

func main() {
	http.HandleFunc("/health", handlers.Health)
	http.ListenAndServe(":8080", nil)
}
