package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/VladiTNT/GoAPI/store/models"
)

func AddTodo(m models.TodoModel) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		var t models.Todo

		// Decode json body
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return err
		}

		// Add the todo to the database
		m.Add(t)

		// Status message
		if err := IndentedJSON(w, map[string]any{
			"Status": "todo created",
		}); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return err
		}

		return nil
	}
}

func GetTodos(m models.TodoModel) HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		todos := m.Get()

		// Write todos
		if err := IndentedJSON(w, &todos); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return err
		}

		return nil
	}
}
