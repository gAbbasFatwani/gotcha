package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"

	"github.com/gAbbasFatwani/gotcha/internal/api"
	"github.com/gAbbasFatwani/gotcha/internal/config"
	"github.com/gAbbasFatwani/gotcha/internal/db"
	"github.com/gAbbasFatwani/gotcha/internal/websocket"
)

func main() {
	_ = godotenv.Load()

	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	zlog.Info().Msg("starting server")

	// init db
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.Init(ctx); err != nil {
		log.Fatalf("db init: %v", err)
	}
	defer db.Close()

	// init redis
	config.InitRedis()
	_, err := config.GetRedis().Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("redis ping: %v", err)
	}

	r := mux.NewRouter()
	api.RegisterRoutes(r)

	// websocket endpoint (no API Key for socket; using token param)
	r.HandleFunc("/ws", websocket.WSHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)
	zlog.Info().Msgf("listening on %s", addr)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: r,
	}
	if err := httpServer.ListenAndServe(); err != nil {
		zlog.Fatal().Err(err).Msg("server closed")
	}
}
