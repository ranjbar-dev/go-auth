package main

import (
	"go-auth/pkg/api"
	"go-auth/pkg/repository"
	"go-auth/pkg/telegram"
	"os"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"
)

func init() {

	// config logger with logrus
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.TraceLevel)
	logrus.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05 -0700",
	})
}

func main() {

	logrus.Trace("Starting ...")

	// create new repository
	repo := repository.NewRepository()

	logrus.Trace("Repository created")

	// create new api service
	api := api.NewApi(repo)

	logrus.Trace("Api service created")

	// create new telegram service
	tel := telegram.NewTelegram(repo)

	logrus.Trace("Telegram service created")

	// start api service in goroutine
	go api.Start()

	logrus.Trace("Api service started")

	// start telegram service in goroutine
	go tel.Start()

	logrus.Trace("Telegram service started")

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Trace("Shutting down ...")

	// shutdown api service
	api.Stop()

	// shutdown telegram service
	tel.Stop()

	logrus.Trace("Adios")
}
