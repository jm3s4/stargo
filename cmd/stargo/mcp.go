package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func newMCPCommand() *cli.Command {
	return &cli.Command{
		Name:      "mcp",
		Usage:     "Run Model Context Protocol (MCP) server over STDIO or inspect tools",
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
				Name:  "list",
				Usage: "List all registered MCP tools and their input schemas",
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
