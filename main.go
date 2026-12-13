package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"enchat/database"
	"enchat/handlers"
)

func main() {
	if err := os.MkdirAll(".local", 0700); err != nil {
		log.Fatal(err)
	}

	db, err := database.Open(".local/enchat.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Welcome to EnChat! Open /register to create an account.")
	})
	mux.HandleFunc("GET /register", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/register.html")
	})
	mux.HandleFunc("POST /register", handlers.Register(db))

	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Register at http://%s/register", server.Addr)
	log.Print(server.ListenAndServe())
}
