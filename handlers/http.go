package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
)

// Send a JSON response to the browser.
func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// Send an error message to the browser.
func problem(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{
		"error": message,
	})
}

// Read JSON data from the browser.
func readBody(
	w http.ResponseWriter,
	r *http.Request,
	result any,
) error {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(result); err != nil {
		return err
	}

	var another any

	if err := decoder.Decode(&another); !errors.Is(err, io.EOF) {
		return errors.New("extra JSON data")
	}

	return nil
}

// Check the origin of browser requests.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")

	if origin == "" {
		return true
	}

	u, err := url.Parse(origin)

	if err != nil {
		return false
	}

	scheme := "http"

	if r.TLS != nil {
		scheme = "https"
	}

	return u.Host == r.Host &&
		u.Scheme == scheme &&
		u.User == nil
}
