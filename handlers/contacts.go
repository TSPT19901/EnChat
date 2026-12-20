package handlers

import (
    "database/sql"
    "net/http"
    "strings"
)

type person struct {
    ID       int64  `json:"id"`
    Username string `json:"username"`
    Name     string `json:"name"`
    Saved    bool   `json:"saved"`
    Online   *bool  `json:"online,omitempty"` // Omitted for people outside this user's contacts.
}

func (a *App) people(w http.ResponseWriter, r *http.Request) {
    me, err := a.currentUser(r)
    if err != nil {
        problem(w, 401, "Sign in")
        return
    }

    query := `WITH people AS (
        SELECT u.id, u.username, p.name,
            EXISTS(SELECT 1 FROM contacts WHERE owner=? AND peer=u.id) AS saved,
            (SELECT MAX(id) FROM messages WHERE (sender_id=? AND receiver_id=u.id)
                OR (receiver_id=? AND sender_id=u.id)) AS latest
        FROM users u JOIN profiles p ON p.user_id=u.id WHERE u.id<>?)
        SELECT id, username, name, saved FROM people `
    args := []any{me.ID, me.ID, me.ID, me.ID}
    switch r.URL.Query().Get("view") {
    case "find":
        query += "WHERE instr(lower(username),lower(?))=1 ORDER BY username LIMIT 50"
        prefix := strings.TrimPrefix(strings.TrimSpace(r.URL.Query().Get("q")), "@")
        args = append(args, prefix)
    case "chats":
        query += "WHERE latest IS NOT NULL ORDER BY latest DESC"
    default:
        query += "WHERE saved ORDER BY name,username"
    }

    rows, err := a.Store.DB.Query(query, args...)
    if err != nil {
        problem(w, 500, "Could not load people")
        return
    }
    defer rows.Close()
    list := []person{}
    for rows.Next() {
        var p person
        if err := rows.Scan(&p.ID, &p.Username, &p.Name, &p.Saved); err != nil {
            problem(w, 500, "Could not read person")
            return
        }
        if p.Saved {
            online := a.Hub.Online(p.ID)
            p.Online = &online
        }
        list = append(list, p)
    }
    if err := rows.Err(); err != nil {
        problem(w, 500, "Could not load people")
        return
    }
    respond(w, 200, list)
}

func (a *App) addContact(w http.ResponseWriter, r *http.Request) {
    me, err := a.currentUser(r)
    if err != nil {
        problem(w, 401, "Sign in")
        return
    }
    var form struct{ Username string }
    if !sameOrigin(r) || readBody(w, r, &form) != nil || me.Username == form.Username {
        problem(w, 400, "Choose another user")
        return
    }
    // The owner always comes from the signed-in session.
    peer, err := a.Store.GetUserByUsername(form.Username)
    if err == sql.ErrNoRows {
        problem(w, 404, "Username not found")
        return
    }
    if err != nil {
        problem(w, 500, "Could not find user")
        return
    }
    _, err = a.Store.DB.Exec(`INSERT INTO contacts(owner, peer)
        VALUES(?, ?) ON CONFLICT(owner, peer) DO NOTHING`, me.ID, peer.ID)
    if err != nil {
        problem(w, 500, "Could not save contact")
        return
    }
    respond(w, 200, map[string]string{"message": "Saved"})
}
