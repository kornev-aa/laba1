package main

import (
    "database/sql"
    "log"
    "net/http"
    "test-server/internal/app"
    "test-server/internal/config"
    "test-server/internal/handlers"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    _ "github.com/mattn/go-sqlite3"
)

func main() {
    cfg := config.Load()

    db, err := sql.Open("sqlite3", cfg.DBPath)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Создаём таблицу, если её нет
    _, err = db.Exec(`CREATE TABLE IF NOT EXISTS messages (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        text TEXT
    )`)
    if err != nil {
        log.Fatal(err)
    }

    repo := &app.SQLiteRepo{DB: db}
    handler := handlers.NewMessageHandler(repo)

    r := chi.NewRouter()
    r.Use(middleware.Logger)
    
    r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("OK"))
    })

    r.Route("/api", func(r chi.Router) {
        r.Get("/messages", handler.GetMessages)
        r.Post("/messages", handler.CreateMessage)
        r.Delete("/messages/{id}", handler.DeleteMessage)
    })

    log.Printf("Server starting on :%s", cfg.Port)
    log.Fatal(http.ListenAndServe(":"+cfg.Port, r))
}
