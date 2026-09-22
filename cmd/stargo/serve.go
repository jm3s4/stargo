package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/urfave/cli/v3"

	"github.com/ju4n97/stargo/internal/app"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/openapi"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/server"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/telemetry"
)

// newServeCommand starts the HTTP API daemon.
func newServeCommand() *cli.Command {
	return &cli.Command{
		Name:      "serve",
		Aliases:   []string{"s"},
		Usage:     "Start the HTTP API server from an entrypoint manifest",
		ArgsUsage: "[manifest path or remote uri]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to entrypoint manifest or remote URI",
				Sources: cli.EnvVars("STARGO_CONFIG"),
			},
			&cli.StringFlag{
				Name:    "project-root",
				Aliases: []string{"r", "root"},
				Usage:   "Root directory for workspace imports (defaults to manifest directory)",
				Sources: cli.EnvVars("STARGO_PROJECT_ROOT"),
			},
			&cli.StringFlag{
				Name:    "host",
				Aliases: []string{"H"},
				Usage:   "Host address to bind the listener",
				Sources: cli.EnvVars("STARGO_HOST", "HOST"),
			},
			&cli.IntFlag{
				Name:    "port",
				Aliases: []string{"p"},
				Usage:   "Port to bind the listener",
				Sources: cli.EnvVars("STARGO_PORT", "PORT"),
			},
			&cli.StringFlag{
				Name:    "log-level",
				Usage:   "Log level (debug, info, warn, error)",
				Sources: cli.EnvVars("STARGO_LOG_LEVEL"),
			},
			&cli.StringFlag{
				Name:    "log-format",
				Usage:   "Log output format (text, json)",
				Sources: cli.EnvVars("STARGO_LOG_FORMAT"),
			},
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "Enable debug logging (shorthand for --log-level=debug)",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			entrypoint, projectRoot, err := resolveTargetAndRoot(cmd)
			if err != nil {
				return err
			}

			engine := runtime.NewEngine(runtime.WithProjectRoot(projectRoot))
			stdlib.Register(engine)

			slog.Info("compiling manifest", "target", entrypoint)
			globals, err := engine.Load(entrypoint)
			if err != nil {
				return fmt.Errorf("manifest load error: %w", err)
			}

			appInstance, err := app.Find(globals)
			if err != nil {
				return fmt.Errorf("%s: %w", entrypoint, err)
			}

			cfg := appInstance.Config
			if host := cmd.String("host"); host != "" {
				cfg.Server.Host = host
			}
			if port := cmd.Int("port"); port != 0 {
				cfg.Server.Port = port
			}
			if cmd.Bool("verbose") {
				cfg.Telemetry.LogLevel = "debug"
			} else if lvl := cmd.String("log-level"); lvl != "" {
				cfg.Telemetry.LogLevel = lvl
			}
			if fmt := cmd.String("log-format"); fmt != "" {
				cfg.Telemetry.LogFormat = fmt
			}

			shutdown, err := telemetry.Setup(ctx, cfg.Telemetry)
			if err != nil {
				return fmt.Errorf("telemetry setup: %w", err)
			}
			defer func() { _ = shutdown(context.Background()) }()

			compiler := openapi.NewCompiler(cfg.OpenAPI, nil)
			openAPIDoc, err := compiler.Compile(appInstance.Endpoints())
			if err != nil {
				return fmt.Errorf("compile openapi: %w", err)
			}

			bundle := i18n.DefaultBundle()
			if cfg.I18n.LocalesDir != "" {
				_ = i18n.LoadDir(bundle, cfg.I18n.LocalesDir)
			}

			endpoints := appInstance.Endpoints()
			slog.Info("server listening", "host", cfg.Server.Host, "port", cfg.Server.Port, "routes", len(endpoints))

			srv := server.NewServer(cfg.Server, engine, bundle, endpoints, openAPIDoc)
			return srv.Start(ctx)
		},
	}
}
