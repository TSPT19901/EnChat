package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Welcome to EnChat!")
	})

	address := "127.0.0.1:8080"
	log.Printf("EnChat is running at http://%s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}
