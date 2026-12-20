package handlers

import (
    "bytes"
    "crypto/tls"
    "crypto/x509"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "net/http/httptest"
    "strconv"
    "strings"
    "testing"
    "time"

    "github.com/gorilla/websocket"
)

// This test simulates three people and a real WSS chat in memory.
func TestFullChatFlowOverWSS(t *testing.T) {
    app, mux := newTestApp(t)
    store := app.Store
    server := httptest.NewTLSServer(mux)
    defer server.Close()
    client := server.Client() // Trusts test-only HTTPS certificate.

    post := func(path, payload string, cookie *http.Cookie) *http.Response {
        t.Helper()
        req, err := http.NewRequest("POST", server.URL+path, strings.NewReader(payload))
        if err != nil {
            t.Fatal(err)
        }
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("Origin", server.URL)
        if cookie != nil {
            req.AddCookie(cookie)
        }
        response, err := client.Do(req)
        if err != nil {
            t.Fatal(err)
        }
        return response
    }
    readResponse := func(response *http.Response, want int) {
        t.Helper()
        defer response.Body.Close()
        if response.StatusCode != want {
            body, _ := io.ReadAll(response.Body)
            t.Fatalf("status %d != %d: %s", response.StatusCode, want, body)
        }
    }

    readCode := func(response *http.Response) string {
        t.Helper()
        defer response.Body.Close()
        var result map[string]string
        if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
            t.Fatal(err)
        }
        code := result["recovery_code"]
        if response.StatusCode != 201 || len(code) != 27 {
            t.Fatalf("Expected a recovery code on success, got status %d", response.StatusCode)
        }
        return code
    }
    codes := make(map[string]string)
    passwords := make(map[string]string)
    for _, name := range []string{"alice", "bob", "charlie"} {
        passwords[name] = newTestPassword(t)
        payload := fmt.Sprintf(`{"name":%q,"username":%q,"email":%q,"password":%q}`,
            name, name, name+"@Example.test", passwords[name])
        codes[name] = readCode(post("/api/register", payload, nil))
        readResponse(post("/api/register", payload, nil), 409)
    }
    readResponse(post("/api/login", `{"username":"alice","password":"wrongpass"}`, nil), 401)

    login := func(identifier, password string) *http.Cookie {
        t.Helper()
        body, _ := json.Marshal(map[string]string{"identifier": identifier, "password": password})
        response := post("/api/login", string(body), nil)
        readResponse(response, 200)
        for _, cookie := range response.Cookies() {
            if cookie.Name == sessionCookie {
                if !cookie.HttpOnly || !cookie.Secure {
                    t.Fatal("Session cookie is not secure on HTTPS")
                }
                return cookie
            }
        }
        t.Fatal("No session cookie")
        return nil
    }
    alice := login("alice", passwords["alice"])
    readResponse(post("/api/contact", `{"username":"bob"}`, alice), 200)
    bob := login("BOB@EXAMPLE.TEST", passwords["bob"])
    charlie := login("charlie", passwords["charlie"])

    // Session API requires a cookie.
    response, err := client.Get(server.URL + "/api/me")
    if err != nil {
        t.Fatal(err)
    }
    readResponse(response, 401)

    aliceUser, err := store.GetUserByUsername("alice")
    if err != nil {
        t.Fatal(err)
    }
    bobUser, err := store.GetUserByUsername("bob")
    if err != nil {
        t.Fatal(err)
    }

    // Unauthenticated WebSocket requests must be rejected.
    unauthorized, err := client.Get(server.URL + "/ws")
    if err != nil {
        t.Fatal(err)
    }
    readResponse(unauthorized, 401)

    pool := x509.NewCertPool()
    pool.AddCert(server.Certificate())
    dialer := websocket.Dialer{TLSClientConfig: &tls.Config{RootCAs: pool}, HandshakeTimeout: 5 * time.Second}
    dial := func(cookie *http.Cookie) *websocket.Conn {
        t.Helper()
        header := http.Header{}
        header.Set("Origin", server.URL)
        header.Set("Cookie", cookie.Name+"="+cookie.Value)
        conn, response, err := dialer.Dial("wss"+strings.TrimPrefix(server.URL, "https")+"/ws", header)
        if err != nil {
            if response != nil {
                t.Log("WebSocket status", response.StatusCode)
            }
            t.Fatal(err)
        }
        return conn
    }
    badHeader := http.Header{}
    badHeader.Set("Origin", "https://not-enchat.example")
    badHeader.Set("Cookie", alice.Name+"="+alice.Value)
    badConn, badResponse, badErr := dialer.Dial("wss"+strings.TrimPrefix(server.URL, "https")+"/ws", badHeader)
    if badConn != nil {
        _ = badConn.Close()
    }
    if badErr == nil || badResponse == nil || badResponse.StatusCode != 403 {
        t.Fatal("WebSocket cross-origin request was not rejected")
    }
    _ = badResponse.Body.Close()

    checkBob := func(wantOnline bool) {
        t.Helper()
        p := listedPerson(t, server, alice, "contacts", "bob")
        if !p.Saved || p.Online == nil || *p.Online != wantOnline {
            t.Fatalf("wrong saved contact status, wanted online=%v", wantOnline)
        }
    }
    checkBob(false)
    aliceConn := dial(alice)
    defer aliceConn.Close()
    readPresence(t, aliceConn) // Initial sync for Alice's tab.
    bobTabOne := dial(bob)
    defer bobTabOne.Close()
    readPresence(t, bobTabOne)
    readPresence(t, aliceConn) // Bob's first tab came online.
    checkBob(true)
    if p := listedPerson(t, server, charlie, "find", "bob"); p.Online != nil {
        t.Fatal("directory exposed an unsaved user's presence")
    }

    bobConn := dial(bob) // A second tab with the same session cookie.
    defer bobConn.Close()
    readPresence(t, bobConn)
    _ = bobTabOne.Close()
    // Wait until the server has processed the closed tab before checking its status.
    deadline := time.Now().Add(4 * time.Second)
    for {
        app.Hub.mu.RLock()
        count := len(app.Hub.clients[bobUser.ID])
        app.Hub.mu.RUnlock()
        if count == 1 {
            break
        }
        if time.Now().After(deadline) {
            t.Fatalf("expected one remaining tab, got %d", count)
        }
        time.Sleep(5 * time.Millisecond)
    }
    checkBob(true)

    if err := aliceConn.WriteJSON(incomingMessage{Type: "chat_message", ReceiverID: bobUser.ID, Content: "Hello Bob!"}); err != nil {
        t.Fatal(err)
    }
    readChat := func(conn *websocket.Conn) visibleMessage {
        t.Helper()
        _ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
        var message visibleMessage
        if err := conn.ReadJSON(&message); err != nil {
            t.Fatal(err)
        }
        if message.Type != "chat_message" {
            t.Fatalf("Unexpected message: %+v", message)
        }
        return message
    }
    a := readChat(aliceConn)
    b := readChat(bobConn)
    if a.Content != "Hello Bob!" || b.Content != "Hello Bob!" || a.ID != b.ID || b.SenderID != aliceUser.ID {
        t.Fatalf("Wrong delivery: %+v %+v", a, b)
    }
    _ = bobConn.Close()
    readPresence(t, aliceConn) // Bob's last tab went offline.
    checkBob(false)

    // The database contains ciphertext, not plaintext.
    rows, err := store.MessagesBetween(aliceUser.ID, bobUser.ID)
    if err != nil || len(rows) != 1 {
        t.Fatalf("database message: %v, rows=%d", err, len(rows))
    }
    if bytes.Contains(rows[0].Ciphertext, []byte("Hello Bob!")) {
        t.Fatal("plaintext saved in database")
    }
    if len(rows[0].Nonce) != 12 {
        t.Fatalf("invalid nonce length: %d", len(rows[0].Nonce))
    }

    getHistory := func(cookie *http.Cookie, targetID int64) []visibleMessage {
        t.Helper()
        req, _ := http.NewRequest("GET", server.URL+"/api/messages?with="+itoa(targetID), nil)
        req.AddCookie(cookie)
        response, err := client.Do(req)
        if err != nil {
            t.Fatal(err)
        }
        defer response.Body.Close()
        if response.StatusCode != 200 {
            t.Fatalf("history status: %d", response.StatusCode)
        }
        var items []visibleMessage
        if err := json.NewDecoder(response.Body).Decode(&items); err != nil {
            t.Fatal(err)
        }
        return items
    }
    if history := getHistory(bob, aliceUser.ID); len(history) != 1 || history[0].Content != "Hello Bob!" {
        t.Fatalf("authorized history incorrect: %+v", history)
    }
    // Charlie cannot read Alice and Bob's messages (even if he specifies Bob).
    if history := getHistory(charlie, bobUser.ID); len(history) != 0 {
        t.Fatalf("third party could read private messages: %+v", history)
    }
    readResponse(post("/api/logout", `{}`, alice), 200)
    req, _ := http.NewRequest("GET", server.URL+"/api/me", nil)
    req.AddCookie(alice)
    response, err = client.Do(req)
    if err != nil {
        t.Fatal(err)
    }
    readResponse(response, 401)
    newPassword := newTestPassword(t)
    resetPayload := fmt.Sprintf(`{"username":"bob","password":%q,"code":%q}`, newPassword, codes["bob"])
    newCode := readCode(post("/api/reset", resetPayload, nil))
    if newCode == codes["bob"] {
        t.Fatal("Recovery code did not rotate")
    }
    readResponse(post("/api/reset", resetPayload, nil), 400)
    readResponse(post("/api/login", fmt.Sprintf(`{"username":"bob","password":%q}`, passwords["bob"]), nil), 401)
    req, _ = http.NewRequest("GET", server.URL+"/api/me", nil)
    req.AddCookie(bob)
    response, err = client.Do(req)
    if err != nil {
        t.Fatal(err)
    }
    readResponse(response, 401)
    login("bob", newPassword)
    login("bob@Example.test", newPassword)
}

func readPresence(t *testing.T, conn *websocket.Conn) {
    t.Helper()
    _ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
    var event struct{ Type string }
    if err := conn.ReadJSON(&event); err != nil || event.Type != "presence_changed" {
        t.Fatalf("expected a presence update, got %q (%v)", event.Type, err)
    }
}

func listedPerson(t *testing.T, server *httptest.Server, cookie *http.Cookie, view, username string) person {
    t.Helper()
    req, err := http.NewRequest("GET", server.URL+"/api/users?view="+view, nil)
    if err != nil {
        t.Fatal(err)
    }
    req.AddCookie(cookie)
    response, err := server.Client().Do(req)
    if err != nil {
        t.Fatal(err)
    }
    defer response.Body.Close()
    var people []person
    if err := json.NewDecoder(response.Body).Decode(&people); err != nil {
        t.Fatal(err)
    }
    for _, p := range people {
        if p.Username == username {
            return p
        }
    }
    t.Fatalf("missing %s in %s", username, view)
    return person{}
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
