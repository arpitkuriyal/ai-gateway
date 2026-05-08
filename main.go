package main

import (
	"ai-backend/config"
	"ai-backend/routes"
	"log"
	"net/http"
)

func main() {
	cfg := config.LoadConfig()
	http.HandleFunc("/chat", routes.ChatHandler(cfg.GroqAPIKey))

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
