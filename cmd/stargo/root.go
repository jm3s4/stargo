package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/ju4n97/stargo/internal/version"
)

// newRootCommand initializes the top-level stargo CLI application.
func newRootCommand() *cli.Command {
	return &cli.Command{
		Name:                  "stargo",
		Usage:                 "Programmable, high-performance API runtime powered by Starlark and Go.",
		Version:               version.GetVersion(),
		Suggest:               true,
		EnableShellCompletion: true,
		Commands: []*cli.Command{
			newServeCommand(),
			newBuildCommand(),
			newTestCommand(),
			newOpenAPICommand(),
			newLintCommand(),
			newRoutesCommand(),
			newMCPCommand(),
			newJobsCommand(),
			newModCommand(),
			newStubCommand(),
			newVersionCommand(),
		},
	}
}

// resolveTarget returns the primary entrypoint target from positional arguments
// or the --config flag. It defaults to "main.star" if none is specified.
func resolveTarget(cmd *cli.Command) string {
	if cmd.Args().Len() > 0 {
		return cmd.Args().First()
	}
	if cfg := cmd.String("config"); cfg != "" {
		return cfg
	}
	return "main.star"
}

// resolveTargetAndRoot resolves the entrypoint canonical path and the project root directory.
func resolveTargetAndRoot(cmd *cli.Command) (entrypoint, projectRoot string, err error) {
	rawTarget := resolveTarget(cmd)
	cleanTarget := filepath.Clean(rawTarget)

	customRoot := cmd.String("project-root")
	if customRoot == "" {
		customRoot = cmd.String("root")
	}

	if customRoot != "" {
		projectRoot = filepath.Clean(customRoot)
		rel, err := filepath.Rel(projectRoot, cleanTarget)
		if err != nil || strings.HasPrefix(rel, "..") {
			return "", "", fmt.Errorf("target %q is outside project root %q", rawTarget, projectRoot)
		}
		entrypoint = "//" + filepath.ToSlash(rel)
	} else {
		projectRoot = filepath.Dir(cleanTarget)
		entrypoint = "//" + filepath.ToSlash(filepath.Base(cleanTarget))
	}

	return entrypoint, projectRoot, nil
}
