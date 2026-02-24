package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	InitDB()

	r := mux.NewRouter()

	r.HandleFunc("/users", CreateUser).Methods("POST")
	r.HandleFunc("/todos", CreateTodo).Methods("POST")
	r.HandleFunc("/todos", UpdateTodo).Methods("PUT")
	r.HandleFunc("/todos/{id}", DeleteTodo).Methods("DELETE")
	r.HandleFunc("/todos", GetTodosByUser).Methods("GET") // ?user_name=Yurii

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
