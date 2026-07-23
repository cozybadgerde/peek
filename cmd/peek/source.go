package main

import (
	"context"
	"io"

	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/config"
)

// newSourceCommand groups views over the configured data sources: the inputs
// peek reads, before any fetching or merging. It is the counterpart to
// `hosts list` (the merged output) and `config show` (the raw settings). The
// set is read-only, so `list` is its only verb.
func newSourceCommand() *cli.Command {
	return &cli.Command{
		Name:  "source",
		Usage: "the configured data sources Peek reads",
		Commands: []*cli.Command{
			{
				Name:   "list",
				Usage:  "print the configured sources, in declared order",
				Action: runSourceList,
			},
		},
	}
}

func runSourceList(_ context.Context, cmd *cli.Command) error {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}
	renderSources(cmd.Root().Writer, cfg.Sources)
	return nil
}

// renderSources prints one block per configured source: the name as the header,
// then its type, priority, and path. Sources are shown in declared order, the
// same as `config show`; the priority column tells you who wins a field
// conflict. No fetch happens, so this never touches a source's file or network.
func renderSources(w io.Writer, sources []config.SourceConfig) {
	fprintf(w, "# %d sources\n", len(sources))
	for _, s := range sources {
		path := s.Path
		if path == "" {
			path = "-"
		}
		fprintf(w, "\n%s\n", s.Name)
		fprintf(w, "  %-10s %s\n", "type", s.Type)
		fprintf(w, "  %-10s %d\n", "priority", s.Priority)
		fprintf(w, "  %-10s %s\n", "path", path)
	}
}
