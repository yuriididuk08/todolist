package main

import "github.com/google/uuid"

type User struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Todo struct {
	ID       uuid.UUID `json:"id"`
	UserName string    `json:"user_name"` // замість UserID
	Title    string    `json:"title"`
	Done     bool      `json:"done"`
}
