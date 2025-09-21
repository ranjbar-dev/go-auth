package api

import (
	"context"
	"go-auth/internal/httpserver"
	"go-auth/pkg/repository"
	"net/http"
	"time"

	"go-auth/config"

	"github.com/sirupsen/logrus"
)

type Api struct {
	hs   *httpserver.HttpServer
	repo *repository.Repository
}

func NewApi(repo *repository.Repository) *Api {

	return &Api{
		hs:   httpserver.NewHttpServer(config.Config.Server.Host, config.Config.Server.Port, false),
		repo: repo,
	}
}

func (a *Api) Start() {

	a.RegisterRoutes()

	go func() {

		if err := a.hs.Serve(); err != nil && err != http.ErrServerClosed {

			logrus.Fatal("Server failed to start:", err)
		}
	}()
}

func (a *Api) Stop() {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	a.hs.Shutdown(ctx)
}
