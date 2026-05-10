package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/VladiTNT/GoAPI/handlers"
	"github.com/VladiTNT/GoAPI/store/models"
)

// fake store, easy to use thanks to our handlers as they ask for interfaces not the sore type itself.
type testStore struct {
	Todos []models.Todo
}

func (ts *testStore) Add(t models.Todo) {
	ts.Todos = append(ts.Todos, t)
}

func (ts *testStore) Get() []models.Todo {
	return ts.Todos
}

// go test -run TestGet ./handlers -v
func TestGet(t *testing.T) {
	// We make a recored and a request
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/todos", nil)
	// store
	ts := new(testStore)
	// make some todos
	t1 := models.Todo{
		Text:      "Do the dishes",
		Done:      false,
		Deadline:  time.Now(),
		CreatedAt: time.Now(),
	}

	t2 := models.Todo{
		Text:      "Walk the dog",
		Done:      true,
		Deadline:  time.Now(),
		CreatedAt: time.Now(),
	}

	ts.Add(t1)
	ts.Add(t2)

	// handler
	if err := handlers.GetTodos(ts)(w, r); err != nil {
		t.Logf("Error handling request: %v\n", err)
		t.Fail()
	}

	var todos []models.Todo

	if err := json.NewDecoder(w.Body).Decode(&todos); err != nil {
		t.Logf("Error decoding body: %v\n", err)
		t.Fail()
	}

	t.Logf("Todos: %v\n", todos)

	if len(todos) != 2 {
		t.Logf("Mismatch, we sent 2 todos got back %d.\n", len(todos))
		t.Fail()
	}
}

func TestPost(t *testing.T) {
	w := httptest.NewRecorder()
	b, _ := json.Marshal(models.Todo{
		Text: "Do the dishes",
		Done: false,
	})
	r := httptest.NewRequest("POST", "/todos", bytes.NewBuffer(b))
	ts := new(testStore)

	if err := handlers.AddTodo(ts)(w, r); err != nil {
		t.Logf("Error handling request: %v\n", err)
		t.Fail()
	}

	t.Logf("Todo: %v\n", ts.Todos[0])
}
