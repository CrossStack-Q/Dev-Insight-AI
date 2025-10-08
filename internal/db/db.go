package db

import (
	"database/sql"
	"log"

	"devinsight-ai/internal/config"

	_ "github.com/lib/pq"
)

func Connect(cfg *config.Config) *sql.DB {
	db, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("Unable to reach database:", err)
	}

	log.Println("✅ Connected to PostgreSQL successfully")
	return db
}
