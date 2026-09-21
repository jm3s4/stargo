package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func newBuildCommand() *cli.Command {
	return &cli.Command{
		Name:      "build",
		Aliases:   []string{"b"},
		Usage:     "Compile manifests, schemas, and configurations into a standalone binary",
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
				Usage:   "Output binary path",
				Value:   "server",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
			return nil
		},
	}
}
