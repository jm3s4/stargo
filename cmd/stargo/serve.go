package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/i18n"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/server"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stdlib/route"
	"github.com/ju4n97/stargo/internal/telemetry"
)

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
				Name:    "host",
				Aliases: []string{"H"},
				Usage:   "Host address to bind the listener (overrides stargo.toml)",
				Sources: cli.EnvVars("STARGO_HOST", "HOST"),
			},
			&cli.IntFlag{
				Name:    "port",
				Aliases: []string{"p"},
				Usage:   "Port to bind the listener (overrides stargo.toml)",
				Sources: cli.EnvVars("STARGO_PORT", "PORT"),
			},
			&cli.StringFlag{
				Name:    "poll-interval",
				Usage:   "Polling interval for remote manifests (e.g. 30s, 5m)",
				Sources: cli.EnvVars("STARGO_POLL_INTERVAL"),
			},
			&cli.StringFlag{
				Name:    "log-level",
				Usage:   "Log level (debug, info, warn, error)",
				Value:   "info",
				Sources: cli.EnvVars("STARGO_LOG_LEVEL"),
			},
			&cli.StringFlag{
				Name:    "log-format",
				Usage:   "Log output format (text, json)",
				Value:   "text",
				Sources: cli.EnvVars("STARGO_LOG_FORMAT"),
			},
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "Enable debug logging (shorthand for --log-level=debug)",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			target := resolveTarget(cmd)

			cfg := config.Default()
			if data, err := os.ReadFile("stargo.toml"); err == nil {
				parsed, err := config.Parse(data)
				if err != nil {
					return fmt.Errorf("config error: %w", err)
				}
				cfg = parsed
			}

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

			appRouter := route.NewRouter()
			engine := runtime.NewEngine(runtime.WithProjectRoot("."))
			stdlib.Register(engine)
			runtime.WithStdModule("route", route.Module(appRouter))(engine)

			bundle := i18n.DefaultBundle()
			if cfg.I18n.LocalesDir != "" {
				_ = i18n.LoadDir(bundle, cfg.I18n.LocalesDir)
			}

			entrypoint := target
			if !strings.HasPrefix(entrypoint, "//") && !strings.HasPrefix(entrypoint, "@") {
				entrypoint = "//" + strings.TrimPrefix(entrypoint, "./")
			}

			slog.Info("compiling manifest", "target", entrypoint)
			if _, err := engine.Load(entrypoint); err != nil {
				return fmt.Errorf("manifest load error: %w", err)
			}

			endpoints := appRouter.Endpoints()
			slog.Info("server listening", "host", cfg.Server.Host, "port", cfg.Server.Port, "routes", len(endpoints))

			srv := server.NewServer(cfg.Server, engine, bundle, endpoints)
			return srv.Start(ctx)
		},
	}
}
