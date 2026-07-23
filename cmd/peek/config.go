package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/source"
)

// newConfigCommand groups the commands that act on peek's own config file:
// where it is, what it resolves to, and scaffolding/editing it.
func newConfigCommand() *cli.Command {
	return &cli.Command{
		Name:  "config",
		Usage: "inspect and scaffold configuration",
		Commands: []*cli.Command{
			{
				Name:   "path",
				Usage:  "print the resolved config file path",
				Action: runConfigPath,
			},
			{
				Name:   "show",
				Usage:  "print the effective config (after defaults) as TOML",
				Action: runConfigShow,
			},
			{
				Name:  "init",
				Usage: "write a commented starter config",
				Flags: []cli.Flag{
					&cli.BoolFlag{
						Name:    flagForce,
						Aliases: []string{"f"},
						Usage:   "overwrite an existing config file",
					},
				},
				Action: runConfigInit,
			},
			{
				Name:   "edit",
				Usage:  "open the config in $EDITOR (scaffolds one if missing)",
				Action: runConfigEdit,
			},
			{
				Name:   "validate",
				Usage:  "check the config for problems without contacting any source",
				Action: runConfigValidate,
			},
		},
	}
}

func runConfigPath(_ context.Context, cmd *cli.Command) error {
	fprintln(cmd.Root().Writer, config.ResolvedPath(cmd.String(flagConfig)))
	return nil
}

func runConfigShow(_ context.Context, cmd *cli.Command) error {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	return cfg.Encode(cmd.Root().Writer)
}

func runConfigInit(_ context.Context, cmd *cli.Command) error {
	path, err := config.Scaffold(cmd.String(flagConfig), cmd.Bool(flagForce))
	if err != nil {
		if errors.Is(err, config.ErrConfigExists) {
			return fmt.Errorf("%w (use --force to overwrite)", err)
		}
		return err
	}
	fprintln(cmd.Root().Writer, "wrote", path)
	return nil
}

func runConfigValidate(_ context.Context, cmd *cli.Command) error {
	rep, err := config.Validate(cmd.String(flagConfig), source.KnownTypes())
	if err != nil {
		return err
	}
	w := cmd.Root().Writer
	switch {
	case rep.UsedDefaults:
		fprintf(w, "ok: no config file at %s, using built-in defaults\n", rep.Path)
	case rep.OK():
		fprintf(w, "ok: %s\n", rep.Path)
	default:
		fprintf(w, "%d problem(s) in %s:\n", len(rep.Problems), rep.Path)
		for _, p := range rep.Problems {
			fprintf(w, "  - %s\n", p)
		}
		// main turns this into a non-zero exit; the detail is already printed.
		return fmt.Errorf("%s: %d problem(s)", rep.Path, len(rep.Problems))
	}
	return nil
}

func runConfigEdit(ctx context.Context, cmd *cli.Command) error {
	path := config.ResolvedPath(cmd.String(flagConfig))
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if _, err := config.Scaffold(path, false); err != nil {
			return err
		}
	}
	return editFile(ctx, path)
}
