package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load("../../.env")
	if err != nil {
		log.Fatal("Error loading .env")
	}
}


func Get(key string) string {
	return os.Getenv(key)
}
