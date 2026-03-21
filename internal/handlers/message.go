package handlers

import (
    "encoding/json"
    "net/http"
    "test-server/internal/app"
    "strconv"
    "github.com/go-chi/chi/v5"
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

func (h *MessageHandler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "Invalid id", http.StatusBadRequest)
        return
    }

    if err := h.repo.DeleteMessage(id); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}
