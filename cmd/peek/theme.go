package main

import (
	"context"

	"github.com/charmbracelet/lipgloss"
	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/theme"
)

// newThemeCommand lists the available themes and previews their colors. The
// theme is chosen in config with `theme = "…"`.
func newThemeCommand() *cli.Command {
	return &cli.Command{
		Name:  "theme",
		Usage: "list color themes and preview their colors",
		Commands: []*cli.Command{
			{
				Name:   "list",
				Usage:  "list available themes (the active one marked)",
				Action: runThemeList,
			},
			{
				Name:   "show",
				Usage:  "preview a theme's colors (defaults to the active one)",
				Action: runThemeShow,
			},
		},
	}
}

func runThemeList(_ context.Context, cmd *cli.Command) error {
	active := activeTheme(cmd)
	w := cmd.Root().Writer
	for _, name := range theme.List() {
		marker := "  "
		if name == active {
			marker = "* "
		}
		fprintf(w, "%s%s\n", marker, name)
	}
	return nil
}

func runThemeShow(_ context.Context, cmd *cli.Command) error {
	name := cmd.Args().First()
	if name == "" {
		name = activeTheme(cmd)
	}

	th, err := theme.Load(name)
	if err != nil {
		return err
	}

	w := cmd.Root().Writer
	fprintf(w, "%s\n\n", th.Name)
	for _, e := range th.Entries() {
		swatch := lipgloss.NewStyle().Foreground(lipgloss.Color(e.Hex)).Render("████")
		fprintf(w, "  %-22s %s  %s\n", e.Key, swatch, e.Hex)
	}
	return nil
}

// activeTheme returns the theme peek would use given the current config,
// falling back to the default name when config can't be loaded or resolved.
func activeTheme(cmd *cli.Command) string {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return theme.DefaultName
	}
	th, err := resolveTheme(cfg)
	if err != nil {
		return theme.DefaultName
	}
	return th.Name
}
