package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
)

func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("config: .env not loaded (ok): %v", err)
	}

	port := getenv("PORT", "8080")
	address := ":" + port

	storageDir := getenv("STORAGE_DIR", "./data/files")

	maxUploadSize := int64(50 * 1024 * 1024)

	if maxUploadSizeTemp := os.Getenv("MAX_UPLOAD_SIZE"); maxUploadSizeTemp != "" {
		maxUploadSizeInt, err := strconv.ParseInt(maxUploadSizeTemp, 10, 64)
		if err != nil || maxUploadSizeInt < 1 {
			log.Printf("config: invalid MAX_UPLOAD_SIZE=%q, using default %d", maxUploadSizeTemp, maxUploadSize)
		} else {
			maxUploadSize = maxUploadSizeInt
		}
	}

	return Config{
		Address:       address,
		StorageDir:    storageDir,
		MaxUploadSize: maxUploadSize,
	}
}

func getenv(key, def string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return def
}
