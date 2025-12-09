package config

import (
	"os"

	_ "github.com/lib/pq"
)

type Config struct {
	StorageType string
	DatabaseURL string
	MySQLURL    string
	FilePath    string
}

func Load() *Config {
	return &Config{
		StorageType: getEnv("STORAGE_TYPE", "postgres"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		MySQLURL:    getEnv("MYSQL_URL", ""),
		FilePath:    getEnv("FILE_PATH", "./data/tasks.json"),
	}
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}
