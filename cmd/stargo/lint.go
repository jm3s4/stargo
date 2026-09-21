package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func newLintCommand() *cli.Command {
	return &cli.Command{
		Name:      "lint",
		Aliases:   []string{"check", "validate"},
		Usage:     "Validate manifest schemas, types, and referential integrity",
		ArgsUsage: "[manifest path]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to entrypoint manifest",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
			return nil
		},
	}
}
