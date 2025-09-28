package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi"
)

const port = "3000"

type app struct {
	server *http.Server
}

func (app app) Run() chan os.Signal {
	go func() {
		if err := app.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			_ = fmt.Errorf("Server error: %s", err)
		}
	}()
	fmt.Println("Server started on port:", port)

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	return stop
}

func (app app) Shutdown() {
	fmt.Println("\nShutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.server.Shutdown(ctx); err != nil {
		fmt.Println("Server forced to shutdown:", err)
	}
	fmt.Println("Server exited.")
}

func NewApp(router *chi.Mux) *app {
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}
	return &app{
		server: server,
	}
}
