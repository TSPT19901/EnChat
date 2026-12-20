package main

import (
    "crypto/rand"
    "encoding/hex"
    "errors"
    "fmt"
    "log"
    "net"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"

    "enchat/database"
    "enchat/handlers"
)

func main() {
    key, err := loadKey()
    if err != nil {
        log.Fatal("Encryption key: ", err)
    }
    path := os.Getenv("ENCHAT_DB_PATH")
    if path == "" {
        path = filepath.Join(".local", "simplified.db")
    }
    store, err := database.Open(path)
    if err != nil {
        log.Fatal("Database: ", err)
    }
    defer store.Close()

    app := handlers.New(store, key)
    mux := http.NewServeMux()
    app.Routes(mux)
    mux.Handle("GET /register", http.RedirectHandler("/register.html", http.StatusFound))
    mux.Handle("/", http.FileServer(http.Dir("web")))
    server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
    addr := os.Getenv("ENCHAT_ADDR")
    if addr == "" {
        addr = "127.0.0.1:8080"
    }
    server.Addr = addr

    cert := os.Getenv("ENCHAT_TLS_CERT")
    privKey := os.Getenv("ENCHAT_TLS_KEY")
    if (cert == "") != (privKey == "") {
        log.Fatal("Set both ENCHAT_TLS_CERT and ENCHAT_TLS_KEY")
    }
    if cert != "" {
        log.Printf("EnChat running over HTTPS at https://%s", addr)
        log.Fatal(server.ListenAndServeTLS(cert, privKey))
    } else {
        // The HTTP mode is for LOCAL development only, never public deployment.
        host, _, err := net.SplitHostPort(addr)
        if err != nil {
            log.Fatal("Invalid ENCHAT_ADDR: ", err)
        }
        ip := net.ParseIP(host)
        if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
            log.Fatal("HTTP is allowed only on localhost. Configure TLS for non-local use")
        }
        log.Printf("EnChat LOCAL DEV at http://%s (use TLS for HTTPS/WSS demo)", addr)
        log.Fatal(server.ListenAndServe())
    }
}

// Setting ENCHAT_KEY_HEX is recommended for deployment. For an easy local
// start, EnChat creates a persistent private key in .local/aes.key automatically.
// Never delete that key while keeping the database: old messages need it.
func loadKey() ([]byte, error) {
    if hexKey := os.Getenv("ENCHAT_KEY_HEX"); hexKey != "" {
        return decodeKey(strings.TrimSpace(hexKey))
    }
    file := filepath.Join(".local", "aes.key")
    b, err := os.ReadFile(file)
    if err == nil {
        return decodeKey(strings.TrimSpace(string(b)))
    }
    if !errors.Is(err, os.ErrNotExist) {
        return nil, err
    }
    if err := os.MkdirAll(".local", 0700); err != nil {
        return nil, err
    }
    key := make([]byte, 32)
    if _, err := rand.Read(key); err != nil {
        return nil, err
    }
    f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
    if err != nil {
        return nil, err
    }
    if _, err := fmt.Fprintln(f, hex.EncodeToString(key)); err != nil {
        f.Close()
        return nil, err
    }
    if err := f.Close(); err != nil {
        return nil, err
    }
    log.Print("Created local AES key at .local/aes.key (keep it private and backed up)")
    return key, nil
}

func decodeKey(value string) ([]byte, error) {
    key, err := hex.DecodeString(value)
    if err != nil || len(key) != 32 {
        return nil, errors.New("key must be exactly 64 hexadecimal characters")
    }
    return key, nil
}
