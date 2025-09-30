package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	db = initDB()

	r := chi.NewRouter()

	r.Get("/tasks", getTasks)
	r.Post("/task", createTask)
	r.Put("/task/{id}", updateTask)
	r.Delete("/task/{id}", deleteTask)

	log.Println("Server is running on port 8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
	http.ListenAndServe(":8080", r)
}
