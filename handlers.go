package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	u.ID = uuid.New()

	_, err := db.Exec("INSERT INTO users(id, name) VALUES($1, $2)", u.ID, u.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Created user: %v\n", u)
	json.NewEncoder(w).Encode(u)
}

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var userID uuid.UUID
	err := db.QueryRow("SELECT id FROM users WHERE name=$1", t.UserName).Scan(&userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusBadRequest)
		return
	}

	t.ID = uuid.New()

	_, err = db.Exec("INSERT INTO todos(id, user_id, title, done) VALUES($1,$2,$3,$4)", t.ID, userID, t.Title, t.Done)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Created todo: %v\n", t)
	json.NewEncoder(w).Encode(t)
}
func GetTodosByUser(w http.ResponseWriter, r *http.Request) {
	userName := r.URL.Query().Get("user_name")
	if userName == "" {
		http.Error(w, "user_name query parameter required", http.StatusBadRequest)
		return
	}

	var userID uuid.UUID
	err := db.QueryRow("SELECT id FROM users WHERE name=$1", userName).Scan(&userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusBadRequest)
		return
	}

	rows, err := db.Query("SELECT id, title, done FROM todos WHERE user_id=$1", userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var todos []map[string]interface{}
	for rows.Next() {
		var id uuid.UUID
		var title string
		var done bool
		rows.Scan(&id, &title, &done)
		todos = append(todos, map[string]interface{}{
			"id":    id,
			"title": title,
			"done":  done,
		})
	}

	json.NewEncoder(w).Encode(todos)
}

func UpdateTodo(w http.ResponseWriter, r *http.Request) {
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE todos SET title=$1, done=$2 WHERE id=$3", t.Title, t.Done, t.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Updated todo: %v\n", t)
	json.NewEncoder(w).Encode(t)
}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := db.Exec("DELETE FROM todos WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Deleted todo: %v\n", id)
	w.WriteHeader(http.StatusNoContent)
}
