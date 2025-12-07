package config

import (
	"log"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/joho/godotenv"
)

type Config struct {
	db *sqlx.DB
}

func Load() *Config {
	envPath := filepath.Join(".", ".env")
	if err := godotenv.Load(envPath); err != nil {
		log.Println("⚠️  No .env file found, using environment variables")
	} else {
		log.Println("✅ Loaded .env file")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatalln("❌ DATABASE_URL is not set. Please set it in .env file or export it")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		log.Fatalln("❌ Failed to connect to DB:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalln("❌ Failed to ping DB:", err)
	}

	log.Println("✅ Database connected with connection pool configured")

	return &Config{
		db: db,
	}
}

// GetDB returns the database connection
func (c *Config) GetDB() *sqlx.DB {
	return c.db
}