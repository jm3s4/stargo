package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/ju4n97/stargo/internal/config"
	"github.com/ju4n97/stargo/internal/openapi"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stdlib/route"
)

func newOpenAPICommand() *cli.Command {
	return &cli.Command{
		Name:      "openapi",
		Aliases:   []string{"oas", "spec"},
		Usage:     "Export OpenAPI 3.2 specification for the compiled manifests",
		ArgsUsage: "[manifest path]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to entrypoint manifest",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Write output to a file instead of stdout",
			},
			&cli.StringFlag{
				Name:    "format",
				Aliases: []string{"f"},
				Usage:   "Output format (json, yaml)",
				Value:   "json",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			target := resolveTarget(cmd)

			cfg := config.Default()
			if data, err := os.ReadFile("stargo.toml"); err == nil {
				if parsed, err := config.Parse(data); err == nil {
					cfg = parsed
				}
			}

			appRouter := route.NewRouter()
			engine := runtime.NewEngine(runtime.WithProjectRoot("."))
			stdlib.Register(engine)
			runtime.WithStdModule("route", route.Module(appRouter))(engine)

			entrypoint := target
			if !strings.HasPrefix(entrypoint, "//") && !strings.HasPrefix(entrypoint, "@") {
				entrypoint = "//" + strings.TrimPrefix(entrypoint, "./")
			}

			if _, err := engine.Load(entrypoint); err != nil {
				return fmt.Errorf("load manifest: %w", err)
			}

			compiler := openapi.NewCompiler(cfg.OpenAPI, nil)
			doc, err := compiler.Compile(appRouter.Endpoints())
			if err != nil {
				return fmt.Errorf("compile openapi: %w", err)
			}

			var payload []byte
			if strings.ToLower(cmd.String("format")) == "yaml" {
				payload = doc.YAML()
			} else {
				payload = doc.JSON()
			}

			if out := cmd.String("output"); out != "" {
				return os.WriteFile(out, payload, 0o644)
			}

			_, err = os.Stdout.Write(payload)
			if !strings.HasSuffix(string(payload), "\n") {
				fmt.Println()
			}
			return err
		},
	}
}
