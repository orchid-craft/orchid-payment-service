package main

import (
	"context"
	"net/mail"
	"os"

	initTaskApplication "github.com/orchid-craft/orchid-payment-service/cmd/task/init"
	"github.com/orchid-craft/orchid-payment-service/config"
	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"
	"github.com/orchid-craft/orchid-payment-service/observability/sentry"

	"github.com/urfave/cli/v3"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	app := &cli.Command{
		Name:    "Command execution for Go API CLI",
		Usage:   "Run task by command CLI for Golang",
		Version: "1.0.0",
		Authors: []any{
			mail.Address{Name: "yudhiana", Address: "yudhiana@orchid-payment-service.co"},
		},
	}
	sentry.InitSentry()

	di, err := container.NewApplicationContainer(config.GetLocalConfig())
	if err != nil {
		panic("Failed to initialize dependencies: " + err.Error())
	}
	defer di.Close() // Ensure cleanup even if app panics

	app.Commands = []*cli.Command{
		initTaskApplication.NewInitTask(di),
		// TODO : add other commands
	}

	err = app.Run(context.Background(), os.Args)
	if err != nil {
		panic(err.Error())
	}
}
