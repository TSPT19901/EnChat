package handlers

import (
    "net/http"

    "enchat/database"
)

type App struct {
    Store *database.Store
    Key   []byte
    Hub   *Hub
}

func New(store *database.Store, key []byte) *App {
    return &App{Store: store, Key: key, Hub: NewHub()}
}

func (a *App) Routes(mux *http.ServeMux) {
    mux.HandleFunc("POST /api/register", a.register)
    mux.HandleFunc("POST /api/login", a.login)
    mux.HandleFunc("POST /api/logout", a.logout)
    mux.HandleFunc("GET /api/me", a.me)
    mux.HandleFunc("POST /api/reset", a.resetPassword)
    mux.HandleFunc("GET /api/users", a.people)
    mux.HandleFunc("POST /api/contact", a.addContact)
    mux.HandleFunc("GET /api/messages", a.history)
    mux.HandleFunc("GET /ws", a.websocket)
}
