package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

var db *sql.DB

func InitDB() {
	dsn := "postgres://postgres:postgres@db:5432/todolist?sslmode=disable"
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
		}
		if err == nil {
			log.Println("Connected to PostgreSQL")
			break
		}
		log.Println("DB ping failed, retrying in 2s...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Could not connect to DB: %v", err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, name TEXT NOT NULL);`)
	db.Exec(`CREATE TABLE IF NOT EXISTS todos (id UUID PRIMARY KEY, user_id UUID REFERENCES users(id), title TEXT NOT NULL, done BOOLEAN DEFAULT false);`)
}
