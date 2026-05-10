package main

import (
	"net/http"

	"github.com/VladiTNT/GoAPI/handlers"
)

// Router configures a router by mapping a URL path with a handler. It's nice to have you API surface
// in a single place.
func (a *App) Router() *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("GET /todos", handlers.GetTodos(a.Store).HandleErr(a.Logger))
	router.HandleFunc("POST /todos", handlers.AddTodo(a.Store).HandleErr(a.Logger))

	return router
}
