package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"enchat/database"
	"enchat/handlers"
)

func main() {
	path := os.Getenv("ENCHAT_DB_PATH")

	if path == "" {
		path = filepath.Join(".local", "simplified.db")
	}

	store, err := database.Open(path)

	if err != nil {
		log.Fatal("Database: ", err)
	}

	defer store.Close()

	app := handlers.New(store)
	mux := http.NewServeMux()

	app.Routes(mux)

	mux.Handle("GET /register",
		http.RedirectHandler("/register.html", http.StatusFound))

	mux.Handle("/", http.FileServer(http.Dir("web")))

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	addr := os.Getenv("ENCHAT_ADDR")

	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	server.Addr = addr

	// HTTP is allowed only for local development.
	host, _, err := net.SplitHostPort(addr)

	if err != nil {
		log.Fatal("Invalid ENCHAT_ADDR: ", err)
	}

	ip := net.ParseIP(host)

	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		log.Fatal("HTTP is allowed only on localhost")
	}

	log.Printf("EnChat at http://%s", addr)
	log.Fatal(server.ListenAndServe())
}
