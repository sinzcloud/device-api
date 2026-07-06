package repository

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Init() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		host := os.Getenv("DB_HOST")
		if host == "" {
			host = "localhost"
		}
		port := os.Getenv("DB_PORT")
		if port == "" {
			port = "5432"
		}
		dsn = fmt.Sprintf("host=%s user=postgres password=123456 dbname=iot port=%s sslmode=disable", host, port)
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Printf("Warning: Failed to open Postgres connection: %v. Running in in-memory mode.\n", err)
		return
	}

	err = db.Ping()
	if err != nil {
		log.Printf("Warning: Failed to ping Postgres database: %v. Running in in-memory mode.\n", err)
		return
	}

	DB = db
	log.Println("Postgres connected successfully")
}


