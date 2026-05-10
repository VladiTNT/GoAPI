package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/VladiTNT/GoAPI/config"
	"github.com/VladiTNT/GoAPI/middleware"
	"github.com/VladiTNT/GoAPI/store"
)

// App is our application struct and it holds all of the application dependencies.
// It also has a Start method, which is the entry point.
type App struct {
	Config *config.Config
	Logger *slog.Logger
	Store  *store.Store
}

// NewApp is a constructor for App. It makes an App with the provided config.
func NewApp(config *config.Config) *App {
	return &App{
		Config: config,
		Logger: slog.New(slog.NewTextHandler(config.LoggerOutput, config.LoggerOptions)),
		Store:  store.NewStore(),
	}
}

func (a *App) Start(ctx context.Context) error {
	// Middleware stack
	mw := middleware.Wrap(
		middleware.Logger,
	)

	// Http server
	srv := NewHttpServer(a.Config, mw(a.Router()))

	// Running the server in a separate goroutine
	go func() {
		fmt.Printf("Server started on port '%s'\n", srv.Addr)
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "Server crash: %v\n", err)
			os.Exit(1)
		}
	}()

	// Waiting for context cancelation
	<-ctx.Done()

	// Shutdown context gives the server a time limit for it's shutdown.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.Config.ServerShutdownTime)
	defer cancel()

	// Shutdown
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	fmt.Println("Server exiting...")

	return nil
}
