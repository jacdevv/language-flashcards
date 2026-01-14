package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

type Environment int
const (
	Development Environment = iota
	Production 
)

type Config struct {
	Port int
	env  Environment
}

type App struct {
	Config *Config
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := &Config{
		Port: 8080,
		env: Development,
	}

	app := &App{
		Config: cfg,
	}

	mux := http.NewServeMux()

	// Handlers

	http.ListenAndServe(fmt.Sprintf(":%d", app.Config.Port), mux)
}
