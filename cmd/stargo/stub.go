package main

import (
	"context"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/ju4n97/stargo/internal/stub"
)

func newStubCommand() *cli.Command {
	return &cli.Command{
		Name:  "stub",
		Usage: "Generate stargo.pyi Python type stubs for editor autocompletion",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Write output to a specific file instead of stdout",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if out := cmd.String("output"); out != "" {
				return os.WriteFile(out, stub.StargoPyi, 0o644)
			}
			_, err := os.Stdout.Write(stub.StargoPyi)
			return err
		},
	}
}
