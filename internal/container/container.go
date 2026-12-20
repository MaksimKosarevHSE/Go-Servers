package container

import (
	"context"
	"net/http"
	"os"
	"time"

	httpapi "github.com/MaksimKosarevHSE/go-simple-servers/internal/http"
	userhandler "github.com/MaksimKosarevHSE/go-simple-servers/internal/http/user"
	userrepo "github.com/MaksimKosarevHSE/go-simple-servers/internal/repository/user"
	userservice "github.com/MaksimKosarevHSE/go-simple-servers/internal/service/user"

	"github.com/go-chi/chi/v5"
)

type Container struct {
	HTTPServer *http.Server
}

func NewContainer() (*Container, error) {
	userRepo := userrepo.NewStubRepository()
	userService := userservice.NewService(userRepo)
	userHandler := userhandler.NewHandler(userService)

	router := chi.NewRouter()
	router.Get("/api/v1/users/{id}", userHandler.GetUser)
	router.Put("/api/v1/users/{id}", userHandler.UpdateUser)
	router.Get("/health", httpapi.Health)
	router.Get("/ready", httpapi.Ready)

	httpServerAddr := "127.0.0.1:8080"
	if httpServerAddrEnv, ok := os.LookupEnv("HTTP_ADDR"); ok {
		httpServerAddr = httpServerAddrEnv
	}

	server := &http.Server{
		Addr:              httpServerAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return &Container{
		HTTPServer: server,
	}, nil
}

func (c *Container) Close(ctx context.Context) error {
	return nil
}
