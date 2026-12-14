package handlers

import (
	"net/http"

	"enchat/database"
)

type App struct {
	Store *database.Store
}

func New(store *database.Store) *App {
	return &App{Store: store}
}

// Connect API addresses to their Go functions.
func (a *App) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/register", a.register)
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/me", a.me)
}
