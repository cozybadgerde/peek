package main

import (
	"os"

	"github.com/muesli/termenv"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/theme"
)

// resolveTheme picks the theme peek will use for cfg. Background detection runs
// only in adaptive mode and only on a color-capable terminal; it falls back to
// the dark theme when the terminal does not report its background.
func resolveTheme(cfg *config.Config) (*theme.Theme, error) {
	choice := theme.Choice{Name: cfg.Theme, Dark: cfg.ThemeDark, Light: cfg.ThemeLight}
	isDark := true
	if cfg.Theme == theme.AdaptiveName {
		isDark = backgroundIsDark()
	}
	return choice.Resolve(isDark)
}

// backgroundIsDark reports whether the terminal has a dark background. On a
// terminal without color support there is nothing to follow, so it reports dark
// (the default theme). termenv already falls back to dark when the background is
// unreported (tmux, Terminal.app) or stdout is not a TTY.
func backgroundIsDark() bool {
	o := termenv.NewOutput(os.Stdout)
	if o.Profile == termenv.Ascii {
		return true
	}
	return o.HasDarkBackground()
}
