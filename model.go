package main

type Task struct {
	ID     int    `db:"id" json:"id"`
	Title  string `db:"title" json:"title"`
	Status bool   `db:"status" json:"status"`
}
