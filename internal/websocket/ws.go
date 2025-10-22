package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gAbbasFatwani/gotcha/internal/auth"
	"github.com/gAbbasFatwani/gotcha/internal/config"
	"github.com/nhooyr/websocket"
	"github.com/rs/zerolog/log"
)

type WSClient struct {
	Conn        *websocket.Conn
	UserID      int64
	DeveloperID int64
}

type WSMessage struct {
	Type    string `json:"type"`
	RoomID  int64  `json:"room_id"`
	Content string `json:"content"`
	UserID  int64  `json:"user_id"`
}

func WSHandler(w http.ResponseWriter, r *http.Request) {
	// token must be provided as ?token=
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "token required", http.StatusUnauthorized)
		return
	}
	claims, err := auth.ParseToken(token)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: []string{"*"},
	})
	if err != nil {
		log.Error().Err(err).Msg("accept ws")
		return
	}
	defer c.Close(websocket.StatusInternalError, "the sky is falling")

	client := &WSClient{
		Conn:        c,
		UserID:      claims.UserID,
		DeveloperID: claims.DeveloperID,
	}

	// Subscribe to Redis channel for this developer (simple fanout)
	redis := config.GetRedis()
	pubsub := redis.Subscribe(context.Background(), channelForDeveloper(client.DeveloperID))
	defer pubsub.Close()

	// Start goroutine to read messages from redis channel and push to client
	go func() {
		ch := pubsub.Channel()
		for msg := range ch {
			_ = websocket.Write(r.Context(), client.Conn, websocket.MessageText, []byte(msg.Payload))
		}
	}()

	// Read loop from socket
	for {
		_, data, err := websocket.Read(r.Context(), c)
		if err != nil {
			log.Info().Err(err).Msg("ws read closed")
			break
		}
		var m WSMessage
		if err := json.Unmarshal(data, &m); err != nil {
			log.Error().Err(err).Msg("invalid ws message")
			continue
		}
		// Persist message in DB (omitted here — call models.CreateMessage)
		// Broadcast: publish to redis channel
		bd, _ := json.Marshal(m)
		_ = redis.Publish(context.Background(), channelForRoom(m.RoomID), string(bd)).Err()

		// Also publish to developer wide channel (optional)
		_ = redis.Publish(context.Background(), channelForDeveloper(client.DeveloperID), string(bd)).Err()
	}

	c.Close(websocket.StatusNormalClosure, "")
}

func channelForRoom(roomID int64) string {
	return fmt.Sprintf("room:%d", roomID)
}

func channelForDeveloper(developerID int64) string {
	return fmt.Sprintf("dev:%d", developerID)
}
