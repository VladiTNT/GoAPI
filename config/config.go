package config

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr               string
	LoggerOutput       io.Writer
	LoggerOptions      *slog.HandlerOptions
	ServerShutdownTime time.Duration
}

func Default() *Config {
	if err := godotenv.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Error loading .env file: %v\n", err)
		os.Exit(1)
	}

	return &Config{
		Addr:               os.Getenv("ADDR"),
		LoggerOutput:       os.Stdout,
		LoggerOptions:      &slog.HandlerOptions{AddSource: false, Level: slog.LevelDebug},
		ServerShutdownTime: 5 * time.Second,
	}
}
