package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func newModCommand() *cli.Command {
	return &cli.Command{
		Name:  "mod",
		Usage: "Manage Starlark package dependencies and vendor directories",
		Commands: []*cli.Command{
			{
				Name:    "get",
				Aliases: []string{"add"},
				Usage:   "Download and add a package dependency",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
			{
				Name:    "remove",
				Aliases: []string{"rm"},
				Usage:   "Remove a package dependency",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
			{
				Name:  "update",
				Usage: "Update package dependencies",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
			{
				Name:  "tidy",
				Usage: "Prune unused dependencies",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
			{
				Name:  "vendor",
				Usage: "Copy all dependencies into a local ./vendor directory",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
					return nil
				},
			},
		},
	}
}
