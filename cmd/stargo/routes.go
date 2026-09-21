package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/ju4n97/stargo/internal/cliutil"
	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib"
	"github.com/ju4n97/stargo/internal/stdlib/app"
)

// newRoutesCommand lists all endpoints registered in the entrypoint manifest.
func newRoutesCommand() *cli.Command {
	return &cli.Command{
		Name:      "routes",
		Usage:     "List all compiled endpoints, contracts, and security rules",
		ArgsUsage: "[manifest path]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to entrypoint manifest",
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

			endpoints := appInstance.Endpoints()
			headers := []string{"METHOD", "PATH", "SUMMARY", "TAG"}
			rows := make([][]string, len(endpoints))

			for i, ep := range endpoints {
				summary := ep.Summary
				if summary == "" {
					summary = "-"
				}
				tag := ep.Tag
				if tag == "" {
					tag = "-"
				}
				rows[i] = []string{ep.Method, ep.Path, summary, tag}
			}

			return cliutil.PrintTable(os.Stdout, headers, rows)
		},
	}
}
