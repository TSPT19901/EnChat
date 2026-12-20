package handlers

import (
    "github.com/gorilla/websocket"
    "sync"
    "time"
)

// A Hub remembers online users. Multiple tabs for the same user are supported.
type Hub struct {
    mu      sync.RWMutex
    clients map[int64]map[*Client]bool
}

type Client struct {
    SessionHash string
    UserID      int64
    Conn        *websocket.Conn
    mu          sync.Mutex // Only one goroutine may write a WebSocket at a time.
}

func NewHub() *Hub { return &Hub{clients: make(map[int64]map[*Client]bool)} }

// Add and Remove report only the first connection and the last disconnection.
func (h *Hub) Add(c *Client) bool {
    h.mu.Lock()
    defer h.mu.Unlock()
    first := len(h.clients[c.UserID]) == 0
    if first {
        h.clients[c.UserID] = make(map[*Client]bool)
    }
    h.clients[c.UserID][c] = true
    return first
}

func (h *Hub) Remove(c *Client) bool {
    h.mu.Lock()
    defer h.mu.Unlock()
    tabs := h.clients[c.UserID]
    if !tabs[c] {
        return false
    }
    delete(tabs, c)
    if len(tabs) > 0 {
        return false
    }
    delete(h.clients, c.UserID)
    return true
}

func (h *Hub) Online(userID int64) bool {
    h.mu.RLock()
    defer h.mu.RUnlock()
    return len(h.clients[userID]) > 0
}

// When a user logs out, disconnect sockets authenticated by that session.
func (h *Hub) CloseSession(hash string) {
    h.mu.RLock()
    var sockets []*Client
    for _, group := range h.clients {
        for c := range group {
            if c.SessionHash == hash {
                sockets = append(sockets, c)
            }
        }
    }
    h.mu.RUnlock()
    for _, c := range sockets {
        _ = c.Conn.Close()
    }
}

func (h *Hub) SendTo(userID int64, data any) {
    h.mu.RLock()
    clients := make([]*Client, 0, len(h.clients[userID]))
    for c := range h.clients[userID] {
        clients = append(clients, c)
    }
    h.mu.RUnlock()
    for _, c := range clients {
        if err := c.Send(data); err != nil {
            // Closing unblocks ReadJSON. The connection handler removes this tab.
            _ = c.Conn.Close()
        }
    }
}

func (c *Client) Send(data any) error {
    c.mu.Lock()
    defer c.mu.Unlock()
    _ = c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
    return c.Conn.WriteJSON(data)
}

func (c *Client) Ping() error {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.Conn.WriteControl(websocket.PingMessage, []byte("ping"), time.Now().Add(10*time.Second))
}

// A password reset closes every active tab for the account.
func (h *Hub) CloseUser(userID int64) {
    h.mu.RLock()
    var tabs []*Client
    for tab := range h.clients[userID] {
        tabs = append(tabs, tab)
    }
    h.mu.RUnlock()
    for _, tab := range tabs {
        _ = tab.Conn.Close()
    }
}
