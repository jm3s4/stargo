package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func newJobsCommand() *cli.Command {
	return &cli.Command{
		Name:      "jobs",
		Aliases:   []string{"job"},
		Usage:     "Inspect and execute scheduled background jobs",
		ArgsUsage: "[manifest path]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to entrypoint manifest",
			},
		},
		Commands: []*cli.Command{
			{
				Name:    "list",
				Aliases: []string{"ls"},
				Usage:   "List all registered background jobs",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
			{
				Name:  "run",
				Usage: "Execute a background job immediately on-demand",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
			return nil
		},
	}
}
