package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func main() {
	e := echo.New()
	e.Use(middleware.RequestLogger())

	env := ReadAppENVs(e.Logger)

	e.GET("/", func(c *echo.Context) error {
		hostname, err := os.Hostname()
		if err != nil {
			hostname = "unknown"
		}

		return c.String(http.StatusOK, "Hello, World from: "+hostname)
	})

	// just simple end point to expose the environment variables
	e.GET("/env", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, env) //don't send all if it contains secrets
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s := http.Server{Addr: ":8080", Handler: e}
	// Start server
	go func() {
		e.Logger.Info("liveness server listening", "addr", 8080)
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			e.Logger.Error("failed to start server", "error", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server with a timeout of 10 seconds.
	<-ctx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	e.Logger.Info("Shutting down")
	if err := s.Shutdown(ctx); err != nil {
		e.Logger.Error("failed to stop server", "error", err)
	}
}
