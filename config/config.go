package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GroqAPIKey string
}

func LoadConfig() *Config {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	key := os.Getenv("GROQ_API_KEY")

	if key == "" {
		log.Fatal("GROQ_API_KEY is not set")
	}

	return &Config{
		GroqAPIKey: key,
	}
}
