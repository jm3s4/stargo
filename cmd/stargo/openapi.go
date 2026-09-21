package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	internalopenapi "github.com/ju4n97/stargo/internal/openapi"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stdlib/app"
)

// newOpenAPICommand exports the OpenAPI 3.2 specification in JSON or YAML.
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

			engine := runtime.NewEngine(runtime.WithProjectRoot("."))
			stdlib.Register(engine)

			entrypoint := target
			if !strings.HasPrefix(entrypoint, "//") && !strings.HasPrefix(entrypoint, "@") {
				entrypoint = "//" + strings.TrimPrefix(entrypoint, "./")
			}

			globals, err := engine.Load(entrypoint)
			if err != nil {
				return fmt.Errorf("load manifest: %w", err)
			}

			appInstance, err := app.Find(globals)
			if err != nil {
				return fmt.Errorf("%s: %w", entrypoint, err)
			}

			compiler := internalopenapi.NewCompiler(appInstance.Config.OpenAPI, nil)
			doc, err := compiler.Compile(appInstance.Endpoints())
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
