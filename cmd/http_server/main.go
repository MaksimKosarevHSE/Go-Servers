package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MaksimKosarevHSE/go-simple-servers/internal/container"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	if err := run(logger); err != nil {
		logger.Error("service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	appCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	cont, err := container.NewContainer(logger) // need close
	if err != nil {
		return err
	}

	httpServerDone := make(chan struct{})
	var httpServerErr error
	go func() {
		httpServerErr = cont.HTTPServer.ListenAndServe()
		close(httpServerDone)
	}()

	logger.Info("service started")
	logger.Info("HTTP server starting", "address", cont.HTTPServer.Addr)

	select {
	case <-appCtx.Done():
		logger.Info("shutdown signal received")
	case <-httpServerDone:
	}

	shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), time.Second*6)
	defer cancelShutdown()

	var shutdownErr error
	if err := cont.HTTPServer.Shutdown(shutdownContext); err != nil {
		shutdownErr = errors.Join(shutdownErr, err)
		if err := cont.HTTPServer.Close(); err != nil {
			shutdownErr = errors.Join(shutdownErr, err)
		}
	}

	select {
	case <-shutdownContext.Done():
	case <-httpServerDone:
		if httpServerErr != nil && httpServerErr != http.ErrServerClosed {
			shutdownErr = errors.Join(shutdownErr, httpServerErr)
		}
	}

	if err := cont.Close(shutdownContext); err != nil {
		shutdownErr = errors.Join(shutdownErr, err)
	}

	if shutdownErr != nil {
		return shutdownErr
	}

	logger.Info("service stopped gracefully")
	return nil
}
