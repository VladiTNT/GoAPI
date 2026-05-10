package store

import (
	"sync"

	"github.com/VladiTNT/GoAPI/store/models"
)

// Store is our mock database for this example. It has the methods to satisfy the TodoModel interface.
type Store struct {
	Todos []models.Todo
	mu    sync.Mutex
}

func NewStore() *Store {
	return &Store{
		Todos: make([]models.Todo, 0, 10),
	}
}

func (s *Store) Add(t models.Todo) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Todos = append(s.Todos, t)
}

func (s *Store) Get() []models.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.Todos
}
