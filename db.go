package main

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var db *sqlx.DB

func initDB() *sqlx.DB {
	var err error
	connStr := "postgres://nazim:2001@localhost/crud_golang?sslmode=disable"
	db, err = sqlx.Connect("postgres", connStr)
	if err != nil {
		log.Fatalln("Failed to connect to the database:", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS task (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		status BOOLEAN NOT NULL DEFAULT FALSE
	);`

	if _, err := db.Exec(schema); err != nil {
		log.Fatalln("Failed to create table:", err)
	}

	return db
}
