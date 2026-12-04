// Package main implements the standalone httpgateway app.
package main

import (
	"fmt"
	"os"

	orb "github.com/go-orb/go-orb"
	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/client"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/server"
	"github.com/go-orb/go-orb/types"

	"github.com/go-orb/plugins/cli/urfave"
	mwlog "github.com/go-orb/plugins/client/middleware/log"
	orbclient "github.com/go-orb/plugins/client/orb"
	grpctransport "github.com/go-orb/plugins/client/orb_transport/grpc"
	memtransport "github.com/go-orb/plugins/client/orb_transport/memory"
	"github.com/go-orb/plugins/codecs/goccyjson"
	protocodec "github.com/go-orb/plugins/codecs/proto"
	yamlcodec "github.com/go-orb/plugins/codecs/yaml"
	"github.com/go-orb/plugins/config/source/file"
	"github.com/go-orb/plugins/log/slog"
	"github.com/go-orb/plugins/registry/mdns"
	regmemory "github.com/go-orb/plugins/registry/memory"
	mgrpc "github.com/go-orb/plugins/server/grpc"
	srvmemory "github.com/go-orb/plugins/server/memory"

	"github.com/go-orb/service/httpgateway/pkg/service"
	"github.com/go-orb/service/httpgateway/pkg/version"
)

func run(appContext *cli.AppContext, args []string) error {
	codecReg := codecs.NewRegistry(goccyjson.New(), protocodec.New(), yamlcodec.New())
	loader := config.NewLoader(codecReg, file.New(codecReg))

	appCfg, flags, err := cli.ParseApp(appContext, urfave.Parse, loader, args)
	if err != nil {
		return err
	}

	if len(appContext.SelectedCommand) == 0 {
		return nil
	}

	switch appContext.SelectedCommand[0] {
	case "health":
		return nil
	case "server":
		svcCtx, err := cli.LoadService(appContext, version.Name, version.Version, loader, appCfg, flags)
		if err != nil {
			return err
		}

		components := types.NewComponents()
		memBus := client.NewMemoryBus()

		logger, err := log.NewRegistry(slog.Plugin).ProvideWithServiceNameField(svcCtx, components)
		if err != nil {
			return err
		}

		regFactory := registry.NewFactory(
			registry.PluginRegistration{Name: mdns.Name, Factory: mdns.Provide},
			registry.PluginRegistration{Name: regmemory.Name, Factory: regmemory.Provide},
		)

		reg, err := regFactory.Provide(svcCtx, components, logger, registry.WithCodecs(codecReg))
		if err != nil {
			return err
		}

		transports := orbclient.NewTransportRegistry()
		grpctransport.Register(transports)
		memtransport.Register(transports)

		clientReg := client.NewRegistry()
		clientReg.RegisterMiddleware(mwlog.Name, mwlog.Provide)
		clientReg.RegisterPlugin(orbclient.Name, orbclient.Provider(orbclient.WithTransports(transports)))

		cliClient, err := clientReg.Provide(
			svcCtx,
			components,
			logger,
			reg,
			client.WithClientCodecs(codecReg),
			client.WithClientMemory(memBus),
		)
		if err != nil {
			return err
		}

		srvReg := server.NewRegistry()
		mgrpc.Register(srvReg)
		srvmemory.Register(srvReg, srvmemory.WithMemory(memBus))

		srv, err := srvReg.Provide(svcCtx, components, logger, reg, server.WithCodecs(codecReg))
		if err != nil {
			return err
		}

		if err := service.Attach(svcCtx, components, logger, cliClient, srv); err != nil {
			return err
		}

		return orb.Run(svcCtx.Context(), components, logger, nil)
	default:
		return fmt.Errorf("unknown action: %s", appContext.SelectedCommand[0])
	}
}

func main() {
	app := cli.App{
		Name:     version.Name,
		Version:  version.Version,
		Usage:    "A foobar example app",
		NoAction: true,
		Flags: []*cli.Flag{
			{
				Name:        "log_level",
				Default:     "INFO",
				EnvVars:     []string{"LOG_LEVEL"},
				ConfigPaths: [][]string{{"logger", "level"}},
				Usage:       "Set the log level, one of TRACE, DEBUG, INFO, WARN, ERROR",
			},
			{
				Name:        "address",
				Default:     ":8080",
				EnvVars:     []string{"HTTPGATEWAY_ADDRESS"},
				ConfigPaths: [][]string{{"httpgateway", "address"}},
				Usage:       "Set the address to listen on",
			},
		},
		Commands: []*cli.Command{},
	}

	app.Commands = append(app.Commands, service.Commands()...)

	appContext := cli.NewAppContext(&app)

	err := run(appContext, os.Args)
	appContext.Close()

	if err != nil {
		//nolint:forbidigo
		fmt.Printf("run error: %s\n", err)
		os.Exit(1)
	}
}
