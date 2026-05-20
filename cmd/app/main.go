package main

import (
	"log"
	"net/http"
	"os"

	"apelsin-esports/internal/app"
)

// @title Apelsin eSports API
// @version 1.0
// @description REST API for games, news, comments, teams, players, matches, and history events.
// @BasePath /
// @schemes http https
// @securityDefinitions.apikey SessionAuth
// @in header
// @name Cookie

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	defer func() {
		if err := application.Close(); err != nil {
			log.Printf("failed to close app resources: %v", err)
		}
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	addr := ":" + port
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, application.Handler()); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
