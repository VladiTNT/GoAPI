package main

import (
	"net/http"

	"github.com/VladiTNT/GoAPI/config"
)

// NewHttpServer is a constructor for an http.Server. It makes a server with the provided config and
// handler.
func NewHttpServer(config *config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:    config.Addr,
		Handler: handler,
	}
}
