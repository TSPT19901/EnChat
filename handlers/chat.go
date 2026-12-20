package handlers

import (
    "net/http"
    "strconv"
    "strings"
    "unicode/utf8"

    "enchat/crypto"
)

type incomingMessage struct {
    Type       string `json:"type"`
    ReceiverID int64  `json:"receiver_id"`
    Content    string `json:"content"`
}

// sendMessage runs once for each message received over the socket.
// The sender ID comes from the session. The browser only chooses the receiver.
func (a *App) sendMessage(senderID int64, incoming incomingMessage) string {
    receiverID := incoming.ReceiverID
    text := strings.TrimSpace(incoming.Content)
    problem := a.checkMessage(senderID, receiverID, incoming.Type, text)
    if problem != "" {
        return problem
    }

    // 1. Encrypt the database copy.
    nonce, ciphertext, err := crypto.EncryptMessage(a.Key, text, senderID, receiverID)
    if err != nil {
        return "Encryption failed"
    }

    // 2. Store the protected message. Do not deliver if saving failed.
    saved, err := a.Store.SaveMessage(senderID, receiverID, nonce, ciphertext)
    if err != nil {
        return "Could not save message"
    }

    // 3. Both participants receive the original text through their open sockets.
    // WSS protects these connections when the server runs with HTTPS.
    message := visibleMessage{
        Type:       "chat_message",
        ID:         saved.ID,
        SenderID:   senderID,
        ReceiverID: receiverID,
        Content:    text,
        CreatedAt:  saved.CreatedAt,
    }
    a.Hub.SendTo(senderID, message)
    a.Hub.SendTo(receiverID, message)
    return ""
}

// Return an empty string when the message can be sent.
func (a *App) checkMessage(senderID, receiverID int64, messageType, text string) string {
    if messageType != "chat_message" {
        return "Unknown message type"
    }
    if text == "" || len(text) > 2000 || !utf8.ValidString(text) {
        return "Message must be 1–2000 bytes"
    }
    if receiverID <= 0 || senderID == receiverID {
        return "Choose another user"
    }
    if _, err := a.Store.GetUserByID(receiverID); err != nil {
        return "Recipient not found"
    }
    connected, err := a.Store.AreContacts(senderID, receiverID)
    if err != nil || !connected {
        return "Add this person to Contacts first."
    }

    return ""
}

type visibleMessage struct {
    Type       string `json:"type"`
    ID         int64  `json:"id"`
    SenderID   int64  `json:"sender_id"`
    ReceiverID int64  `json:"receiver_id"`
    Content    string `json:"content"`
    CreatedAt  string `json:"created_at"`
}

// Only read conversations that include the signed-in user.
func (a *App) history(w http.ResponseWriter, r *http.Request) {
    user, err := a.currentUser(r)
    if err != nil {
        problem(w, 401, "Please log in")
        return
    }
    otherID, err := strconv.ParseInt(r.URL.Query().Get("with"), 10, 64)
    if err != nil || otherID <= 0 || otherID == user.ID {
        problem(w, 400, "Choose another user")
        return
    }
    if _, err := a.Store.GetUserByID(otherID); err != nil {
        problem(w, 404, "User not found")
        return
    }
    stored, err := a.Store.MessagesBetween(user.ID, otherID)
    if err != nil {
        problem(w, 500, "Unable to read history")
        return
    }
    messages := make([]visibleMessage, 0, len(stored))
    for _, m := range stored {
        plain, err := crypto.DecryptMessage(
            a.Key, m.Nonce, m.Ciphertext,
            m.SenderID, m.ReceiverID,
        )
        if err != nil {
            problem(w, 500, "Unable to decrypt message history")
            return
        }
        messages = append(messages, visibleMessage{
            Type:       "chat_message",
            ID:         m.ID,
            SenderID:   m.SenderID,
            ReceiverID: m.ReceiverID,
            Content:    plain,
            CreatedAt:  m.CreatedAt,
        })
    }
    respond(w, 200, messages)
}
