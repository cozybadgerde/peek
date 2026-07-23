package main

import (
	"context"
	"io"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/connect"
	"github.com/cozybadgerde/peek/internal/inventory"
	"github.com/cozybadgerde/peek/internal/source"
)

// newHostsCommand groups the resolved-inventory views: the hosts peek can see
// after merging every source. The set is read-only, so `list` is its only verb.
func newHostsCommand() *cli.Command {
	return &cli.Command{
		Name:  "hosts",
		Usage: "the resolved set of hosts, merged across every source",
		Commands: []*cli.Command{
			{
				Name:   "list",
				Usage:  "print all hosts, merged from every source, with provenance",
				Action: runHostsList,
			},
		},
	}
}

// newListCommand is the blessed top-level shortcut for `peek hosts list`.
func newListCommand() *cli.Command {
	return &cli.Command{
		Name:   "list",
		Usage:  "shortcut for `peek hosts list`",
		Action: runHostsList,
	}
}

func runHostsList(ctx context.Context, cmd *cli.Command) error {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return err
	}

	providers, err := source.Build(cfg)
	if err != nil {
		return err
	}

	inv, errs := source.Collect(ctx, providers)
	for _, e := range errs {
		fprintln(os.Stderr, "peek:", e)
	}

	renderInventory(cmd.Root().Writer, cfg, inv)
	return nil
}

// renderInventory prints a plain-text dump of the merged inventory: one block
// per server with its winning fields, provenance, conflicts, and the available
// connection commands (the default marked with an arrow). Handy for scripting
// and for checking that a freshly written config produces the servers you
// expect.
func renderInventory(w io.Writer, cfg *config.Config, inv *inventory.Inventory) {
	servers := inv.Servers()
	fprintf(w, "# %d servers\n", len(servers))
	for _, s := range servers {
		fprintf(w, "\n%s  [%s]\n", s.Name, joinSources(s))
		for _, f := range s.Fields() {
			a := s.Attributes[f]
			fprintf(w, "  %-12s %s  (%s)\n", f, a.Value, a.Source)
			for _, c := range s.Conflicts(f) {
				fprintf(w, "  %-12s also: %s (%s)\n", "", c.Value, c.Source)
			}
		}
		for i, m := range connect.Available(s, cfg.Connections, cfg.ConnectionOrder) {
			tag := "      "
			if i == 0 {
				tag = "  (->) "
			}
			fprintf(w, "%s%-6s %s\n", tag, m.Name, m.Command)
		}
	}
}

func joinSources(s *inventory.Server) string {
	out := ""
	for i, src := range s.Sources() {
		if i > 0 {
			out += ", "
		}
		out += src
	}
	return out
}
