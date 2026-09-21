package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func newTestCommand() *cli.Command {
	return &cli.Command{
		Name:      "test",
		Aliases:   []string{"t"},
		Usage:     "Discover and execute Starlark unit test suites",
		ArgsUsage: "[patterns...]",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to entrypoint manifest",
			},
			&cli.StringFlag{
				Name:    "run",
				Aliases: []string{"r"},
				Usage:   "Run only test functions matching the regular expression",
			},
			&cli.StringFlag{
				Name:  "timeout",
				Usage: "Overall test execution timeout (e.g. 10m)",
			},
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "Enable verbose per-test reporting",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Printf("The %q command is reserved for a future release\n", cmd.Name)
			return nil
		},
	}
}
