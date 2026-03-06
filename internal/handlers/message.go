package handlers

import (
    "encoding/json"
    "net/http"
    "test-server/internal/app"
)

type MessageHandler struct {
    repo app.Repository
}

func NewMessageHandler(repo app.Repository) *MessageHandler {
    return &MessageHandler{repo: repo}
}

func (h *MessageHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
    messages, err := h.repo.GetMessages()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(messages)
}

func (h *MessageHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
    var msg string
    if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }
    if err := h.repo.SaveMessage(msg); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
}
