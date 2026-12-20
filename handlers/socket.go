package handlers

import (
    "log"
    "net/http"
    "time"

    "github.com/gorilla/websocket"
)

func (a *App) websocket(w http.ResponseWriter, r *http.Request) {
    user, err := a.currentUser(r)
    if err != nil {
        problem(w, 401, "Please log in")
        return
    }
    upgrader := websocket.Upgrader{
        ReadBufferSize: 1024, WriteBufferSize: 1024,
        CheckOrigin: func(r *http.Request) bool {
            return r.Header.Get("Origin") != "" && sameOrigin(r)
        },
    }
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return
    }
    cookie, _ := r.Cookie(sessionCookie) // Already validated by currentUser.
    client := &Client{Conn: conn, UserID: user.ID, SessionHash: tokenHash(cookie.Value)}
    firstTab := a.Hub.Add(client)
    defer func() {
        _ = conn.Close()
        if a.Hub.Remove(client) {
            a.notifyContactOwners(user.ID)
        }
    }()
    if _, err := a.currentUser(r); err != nil {
        return
    }
    // This tab can now receive changes. Ask it to load a fresh contact list,
    // including any changes missed while it was disconnected.
    if err := client.Send(map[string]string{"type": "presence_changed"}); err != nil {
        return
    }
    if firstTab {
        a.notifyContactOwners(user.ID)
    }
    conn.SetReadLimit(4096)
    _ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
    conn.SetPongHandler(func(string) error {
        return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
    })
    stop := make(chan struct{})
    defer close(stop)
    go a.heartbeat(r, client, stop)
    for {
        var incoming incomingMessage
        if err := conn.ReadJSON(&incoming); err != nil {
            return
        }
        if _, err := a.currentUser(r); err != nil {
            return
        }
        if reason := a.sendMessage(user.ID, incoming); reason != "" {
            _ = client.Send(map[string]string{"type": "error", "message": reason})
        }
    }
}

// A missed heartbeat eventually triggers the read deadline in websocket.
func (a *App) heartbeat(r *http.Request, client *Client, stop <-chan struct{}) {
    conn := client.Conn
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            if _, err := a.currentUser(r); err != nil {
                _ = conn.WriteControl(websocket.CloseMessage,
                    websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "Sign in again"),
                    time.Now().Add(time.Second))
                _ = conn.Close()
                return
            }
            if err := client.Ping(); err != nil {
                _ = conn.Close()
                return
            }
        case <-stop:
            return
        }
    }
}

// Send a signal only to people who saved this user. Their next contacts
// request reads the current state, even if two tabs changed in quick succession.
func (a *App) notifyContactOwners(userID int64) {
    owners, err := a.Store.ContactOwners(userID)
    if err != nil {
        log.Print("Could not load contacts for presence update: ", err)
        return
    }
    for _, owner := range owners {
        a.Hub.SendTo(owner, map[string]string{"type": "presence_changed"})
    }
}
