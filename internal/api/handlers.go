package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gAbbasFatwani/gotcha/internal/auth"
	"github.com/gAbbasFatwani/gotcha/internal/db"
	"github.com/gAbbasFatwani/gotcha/internal/models"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

// Note: password hashing omitted for brevity. Use bcrypt in production.

func RegisterRoutes(r *mux.Router) {
	r.Handle("/register", APIKeyMiddleware(http.HandlerFunc(RegisterHandler))).Methods("POST")
	r.Handle("/login", APIKeyMiddleware(http.HandlerFunc(LoginHandler))).Methods("POST")
	r.Handle("/rooms", APIKeyMiddleware(http.HandlerFunc(CreateRoomHandler))).Methods("POST")
	r.Handle("/rooms/{id}/messages", APIKeyMiddleware(http.HandlerFunc(GetRoomMessagesHandler))).Methods("GET")
}

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	developerID := r.Context().Value(DeveloperIDKey).(int64)

	// Create user (password hash omitted)
	var user models.User
	err := db.Pool.QueryRow(context.Background(),
		"INSERT INTO users (developer_id, username, password_hash) VALUES ($1,$2,$3) RETURNING id, created_at",
		developerID, req.Username, req.Password).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		http.Error(w, "failed create user", 500)
		return
	}
	token, _ := auth.CreateUserToken(user.ID, developerID, 24*30*time.Hour)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"user_id": user.ID, "token": token})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	developerID := r.Context().Value(DeveloperIDKey).(int64)
	var id int64
	var pw string
	err := db.Pool.QueryRow(context.Background(),
		"SELECT id, password_hash FROM users WHERE developer_id=$1 AND username=$2 LIMIT 1",
		developerID, req.Username).Scan(&id, &pw)
	if err != nil {
		http.Error(w, "invalid credentials", 401)
		return
	}
	// password compare omitted for brevity
	token, _ := auth.CreateUserToken(id, developerID, 24*30*time.Hour)
	json.NewEncoder(w).Encode(map[string]any{"user_id": id, "token": token})
}

type createRoomRequest struct {
	Name string `json:"name"`
}

func CreateRoomHandler(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	developerID := r.Context().Value(DeveloperIDKey).(int64)
	var id int64
	err := db.Pool.QueryRow(context.Background(),
		"INSERT INTO rooms (developer_id, name) VALUES ($1,$2) RETURNING id", developerID, req.Name).Scan(&id)
	if err != nil {
		log.Error().Err(err).Msg("create room")
		http.Error(w, "failed create room", 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"room_id": id})
}

func GetRoomMessagesHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomIDStr := vars["id"]
	roomID, _ := strconv.ParseInt(roomIDStr, 10, 64)
	rows, err := db.Pool.Query(context.Background(), "SELECT id, room_id, user_id, content, created_at FROM messages WHERE room_id=$1 ORDER BY created_at DESC LIMIT 100", roomID)
	if err != nil {
		http.Error(w, "failed", 500)
		return
	}
	defer rows.Close()
	var msgs []models.Message
	for rows.Next() {
		var m models.Message
		_ = rows.Scan(&m.ID, &m.RoomID, &m.UserID, &m.Content, &m.CreatedAt)
		msgs = append(msgs, m)
	}
	json.NewEncoder(w).Encode(msgs)
}
