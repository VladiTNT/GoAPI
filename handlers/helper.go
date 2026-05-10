package handlers

import (
	"encoding/json"
	"net/http"
)

func IndentedJSON(w http.ResponseWriter, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	w.Header().Set("Content-Type", "application/json")
	return enc.Encode(v)
}
