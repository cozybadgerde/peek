// Command peek is a cozy TUI for browsing a server inventory merged from many
// data sources, and connecting to the selected machine.
package main

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/source"
	"github.com/cozybadgerde/peek/internal/ui"
	"github.com/cozybadgerde/peek/internal/version"
)

func main() {
	cli.VersionPrinter = func(cmd *cli.Command) {
		fprintln(cmd.Root().Writer, version.Info())
	}

	if err := newRootCommand().Run(context.Background(), os.Args); err != nil {
		fprintln(os.Stderr, "peek:", err)
		os.Exit(1)
	}
}

// newRootCommand assembles the command tree. Bare `peek` (no subcommand) runs
// the root Action and launches the TUI; subcommands surface the rest.
func newRootCommand() *cli.Command {
	return &cli.Command{
		Name:                  "peek",
		Usage:                 "Cozy peek at your server inventory.",
		Version:               version.Version,
		EnableShellCompletion: true,
		ConfigureShellCompletionCommand: func(command *cli.Command) {
			command.Hidden = false
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flagConfig,
				Usage: "path to config file (overrides discovery)",
			},
		},
		Commands: []*cli.Command{
			newVersionCommand(),
			newAboutCommand(),
			newConfigCommand(),
			newInventoryCommand(),
			newSourceCommand(),
			newThemeCommand(),
			newHostsCommand(),
			newListCommand(),
		},
		Action: runRoot,
	}
}

// Flag names shared between a flag's declaration and the handlers that read it.
const (
	flagConfig = "config"
	flagForce  = "force"
	flagPath   = "path"
)

// loadConfig loads the config named by the global --config flag (empty means
// discovery). It is the one preamble every config-consuming handler shares.
func loadConfig(cmd *cli.Command) (*config.Config, error) {
	return config.Load(cmd.String(flagConfig))
}

// runRoot launches the TUI. Bare `peek` takes no positional arguments, so an
// unknown subcommand (which cli passes through as a stray arg) is rejected here
// rather than silently opening the TUI.
func runRoot(_ context.Context, cmd *cli.Command) error {
	if args := cmd.Args(); args.Len() > 0 {
		return fmt.Errorf("unknown command %q", args.First())
	}

	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}

	providers, err := source.Build(cfg)
	if err != nil {
		return err
	}

	thm, err := resolveTheme(cfg)
	if err != nil {
		return err
	}

	if _, err := tea.NewProgram(ui.New(cfg, providers, thm), tea.WithAltScreen()).Run(); err != nil {
		return err
	}
	return nil
}
