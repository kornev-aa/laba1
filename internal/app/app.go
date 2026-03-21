package app

import "database/sql"

type Repository interface {
    SaveMessage(text string) error
    GetMessages() ([]string, error)
    DeleteMessage(id int) error
}

type SQLiteRepo struct {
    DB *sql.DB
}

func (r *SQLiteRepo) SaveMessage(text string) error {
    _, err := r.DB.Exec("INSERT INTO messages (text) VALUES (?)", text)
    return err
}

func (r *SQLiteRepo) GetMessages() ([]string, error) {
    rows, err := r.DB.Query("SELECT text FROM messages ORDER BY id DESC")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var messages []string
    for rows.Next() {
        var text string
        rows.Scan(&text)
        messages = append(messages, text)
    }
    return messages, nil
}

func (r *SQLiteRepo) DeleteMessage(id int) error {
    _, err := r.DB.Exec("DELETE FROM messages WHERE id = ?", id)
    return err
}
