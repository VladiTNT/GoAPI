package handlers

import (
	"log/slog"
	"net/http"
)

// HandlerFunc is a custom HandlerFunc that returns an error. This is in order to simplify
// error handling. You could have different HandlerFunc's for different business logic and give
// each one a different HandleErr method.
//
// You could also make a custom error type for this function to return for more flexibility.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// HandleErr is a method that wraps around our custom HandlerFunc in order to handle it's error.
func (h HandlerFunc) HandleErr(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			// Log the message with our logger.
			logger.Error(err.Error())
			// Send a JSON error message to the client.
			IndentedJSON(w, map[string]any{"Error": err.Error()})
		}
	}
}
