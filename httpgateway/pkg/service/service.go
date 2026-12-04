// Package service implements the httpgateway service.
package service

import (
	"fmt"

	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/client"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/server"
	"github.com/go-orb/go-orb/types"
	"github.com/go-orb/service/httpgateway/pkg/httpgateway_handler"
	"github.com/go-orb/service/httpgateway/pkg/httpgateway_server"
	"github.com/go-orb/service/httpgateway/pkg/version"
)

// Name is the default service name.
//
//nolint:gochecknoglobals
var Name = version.Name

// MainCommands returns the commands which get appended to a monolith App using the default Name.
func MainCommands() []*cli.Command {
	return MainCommandsFor(Name)
}

// MainCommandsFor returns the commands which get appended to a monolith App using a custom service name.
func MainCommandsFor(serviceName string) []*cli.Command {
	return []*cli.Command{
		{
			Name:        "httpgateway",
			Service:     serviceName,
			Category:    "service",
			Subcommands: CommandsFor(serviceName),
			NoAction:    true,
		},
	}
}

// Commands returns commands specific to the service using the default Name.
func Commands() []*cli.Command {
	return CommandsFor(Name)
}

// CommandsFor returns commands specific to the service using a custom service name.
func CommandsFor(serviceName string) []*cli.Command {
	return []*cli.Command{
		{
			Name:    "server",
			Service: serviceName,
			Usage:   fmt.Sprintf("Start the %s server", serviceName),
		},
		{
			Name:    "health",
			Service: serviceName,
			Usage:   fmt.Sprintf("Check the health of the %s service", serviceName),
		},
	}
}

// ProvideClientOpts provides default options for the go-orb client.
func ProvideClientOpts() ([]client.Option, error) {
	return []client.Option{client.WithClientMiddleware(client.MiddlewareConfig{Name: "log"})}, nil
}

// Attach constructs the httpgateway server and RPC handler and registers them as components.
// It depends solely on go-orb interfaces and never imports concrete plugin packages.
func Attach(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	logger log.Logger,
	cli client.Type,
	srv server.Server,
) error {
	gw, err := httpgateway_server.Provide(svcCtx, components, logger, cli)
	if err != nil {
		return err
	}

	h, err := httpgateway_handler.Provide(logger, srv, components, gw)
	if err != nil {
		return err
	}

	if err := components.Add(gw, types.PriorityHandler-10); err != nil {
		return err
	}

	return components.Add(h, types.PriorityHandler)
}
