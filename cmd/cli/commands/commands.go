package commands

import (
	"net/mail"
	InitHandler "github.com/orchid-craft/orchid-payment-service/cmd/cli/handler/init"
	"github.com/orchid-craft/orchid-payment-service/internal/bootstrap/container"

	"github.com/urfave/cli/v3"
)

type BaseCommand struct {
	*cli.Command
	*container.DirectInjection
}

func NewBaseCommand(di *container.DirectInjection) *BaseCommand {
	app := &cli.Command{
		Name:    "Command execution for Go API CLI",
		Usage:   "Run task by command CLI for Golang",
		Version: "1.0.0",
		Authors: []any{
			mail.Address{Name: "yudhiana", Address: "yudhiana@orchid-payment-service.co"},
		},
	}

	return &BaseCommand{
		Command:         app,
		DirectInjection: di,
	}
}

func (base *BaseCommand) GetCommands() *BaseCommand {

	base.Commands = []*cli.Command{
		InitHandler.NewApplication(base.DirectInjection),
		// TODO : add other commands
	}
	return base
}
