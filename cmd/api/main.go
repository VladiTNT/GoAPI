package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/VladiTNT/GoAPI/config"
)

func main() {
	// Config
	cfg := config.Default()
	// App
	app := NewApp(cfg)

	// We make a context tied to the Interrupt signal, we can trigger an Interrupt by pressing
	// Ctrl+C in the terminal.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Application entry point
	if err := app.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error shutting down server: %v\n", err)
		os.Exit(1)
	}
}
