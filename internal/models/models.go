package models

import (
	"context"
	"time"

	"github.com/gAbbasFatwani/gochat/internal/db"
)

type Developer struct {
	ID        int64
	Name      string
	APIKey    string
	CreatedAt time.Time
}

type User struct {
	ID           int64
	DeveloperID  int64
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}

type Room struct {
	ID          int64
	DeveloperID int64
	Name        string
	IsPrivate   bool
	CreatedAt   time.Time
}

type Message struct {
	ID        int64
	RoomID    int64
	UserID    *int64
	Content   string
	CreatedAt time.Time
}

// Example function: create message
func CreateMessage(ctx context.Context, m *Message) error {
	row := db.Pool.QueryRow(ctx,
		`INSERT INTO messages (room_id, user_id, content) VALUES ($1,$2,$3) RETURNING id, created_at`,
		m.RoomID, m.UserID, m.Content)
	return row.Scan(&m.ID, &m.CreatedAt)
}
