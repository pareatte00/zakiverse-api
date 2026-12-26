package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func loadEnvFile() {
	err := godotenv.Load(".env")
	if err != nil {
		if _, statErr := os.Stat(".env"); os.IsNotExist(statErr) {
			return
		}
		log.Fatalf("Failed to load environment file: %v", err)
	}
}
