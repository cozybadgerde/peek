package main

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/version"
)

// Project metadata shown by `about`. The license matches the repository's
// LICENSE file.
const (
	homepage = "https://github.com/cozybadgerde/peek"
	issues   = homepage + "/issues"
	contact  = "hello@cozybadger.de"
	license  = "BSD 3-Clause (c) 2026 Daniel Schier"
)

// newVersionCommand prints the version. It mirrors the --version flag so both
// `peek version` and `peek --version` produce the same one-line output.
func newVersionCommand() *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "print version and exit",
		Action: func(_ context.Context, cmd *cli.Command) error {
			fprintln(cmd.Root().Writer, version.Info())
			return nil
		},
	}
}

// newAboutCommand prints license and contact information. The first line reuses
// the root command's name and slogan, so the slogan is defined in exactly one
// place (the root Usage).
func newAboutCommand() *cli.Command {
	return &cli.Command{
		Name:  "about",
		Usage: "print license and contact information",
		Action: func(_ context.Context, cmd *cli.Command) error {
			w := cmd.Root().Writer
			fprintf(w, "%s - %s\n\n", cmd.Root().Name, cmd.Root().Usage)
			fprintf(w, "%-10s %s\n", "Homepage:", homepage)
			fprintf(w, "%-10s %s\n", "Issues:", issues)
			fprintf(w, "%-10s %s\n", "Contact:", contact)
			fprintf(w, "%-10s %s\n", "License:", license)
			return nil
		},
	}
}
