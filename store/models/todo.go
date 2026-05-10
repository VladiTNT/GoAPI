package models

import "time"

// Interface can be useful to have more flexibility for you data type, it allows you to make mock stores.
type TodoModel interface {
	Add(t Todo)
	Get() []Todo
}

// This is our data type for this example.
type Todo struct {
	Text      string    `json:"text"`
	Done      bool      `json:"done"`
	Deadline  time.Time `json:"deadline"`
	CreatedAt time.Time `json:"created_at"`
}
