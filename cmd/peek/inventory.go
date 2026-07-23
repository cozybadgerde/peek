package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/urfave/cli/v3"

	"github.com/cozybadgerde/peek/internal/inventory"
	"github.com/cozybadgerde/peek/internal/source"
)

// newInventoryCommand groups the commands that act on your authored YAML
// inventory file (one source among several), as opposed to `hosts`, which is
// the resolved set merged across every source. The --path flag is inherited by
// every subcommand and overrides the configured/default file.
func newInventoryCommand() *cli.Command {
	return &cli.Command{
		Name:  "inventory",
		Usage: "manage your authored YAML inventory file",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  flagPath,
				Usage: "inventory file to act on (overrides the configured yaml source)",
			},
		},
		Commands: []*cli.Command{
			{
				Name:  "init",
				Usage: "write a commented starter inventory",
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: flagForce, Aliases: []string{"f"}, Usage: "overwrite an existing inventory file"},
				},
				Action: runInventoryInit,
			},
			{Name: "edit", Usage: "open the inventory in $EDITOR (scaffolds one if missing)", Action: runInventoryEdit},
			{Name: "list", Usage: "print the hosts you declared, parsed", Action: runInventoryList},
			{Name: "show", Usage: "print the raw inventory file", Action: runInventoryShow},
			{Name: "validate", Usage: "parse the inventory and report problems", Action: runInventoryValidate},
		},
	}
}

// inventoryTarget resolves which file to act on and its field mapping, loading
// config so the Model-B precedence (flag > configured yaml source > default)
// applies.
func inventoryTarget(cmd *cli.Command) (path string, mapping map[string]string, configured bool, err error) {
	cfg, err := loadConfig(cmd)
	if err != nil {
		return "", nil, false, err
	}
	path, src, err := source.ResolveInventory(cfg, cmd.String(flagPath))
	if err != nil {
		return "", nil, false, err
	}
	if src != nil {
		return path, src.Map, true, nil
	}
	return path, nil, false, nil
}

func runInventoryInit(_ context.Context, cmd *cli.Command) error {
	path, _, configured, err := inventoryTarget(cmd)
	if err != nil {
		return err
	}
	written, err := source.ScaffoldInventory(path, cmd.Bool(flagForce))
	if err != nil {
		if errors.Is(err, source.ErrInventoryExists) {
			return fmt.Errorf("%w (use --force to overwrite)", err)
		}
		return err
	}
	w := cmd.Root().Writer
	fprintln(w, "wrote", written)
	if !configured {
		fprintf(w, "\nAdd it to your config so peek reads it:\n\n"+
			"  [[sources]]\n  type = \"yaml\"\n  name = \"inventory\"\n  priority = 20\n  path = %q\n", written)
	}
	return nil
}

func runInventoryEdit(ctx context.Context, cmd *cli.Command) error {
	path, _, _, err := inventoryTarget(cmd)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if _, err := source.ScaffoldInventory(path, false); err != nil {
			return err
		}
	}
	return editFile(ctx, path)
}

func runInventoryList(_ context.Context, cmd *cli.Command) error {
	path, mapping, _, err := inventoryTarget(cmd)
	if err != nil {
		return err
	}
	recs, err := source.ReadInventory(path, mapping)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no inventory at %s (run `peek inventory init`)", path)
		}
		return err
	}
	renderRecords(cmd.Root().Writer, path, recs)
	return nil
}

func runInventoryShow(_ context.Context, cmd *cli.Command) error {
	path, _, _, err := inventoryTarget(cmd)
	if err != nil {
		return err
	}
	// #nosec G304 -- path is the user's own inventory (configured or --path).
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no inventory at %s (run `peek inventory init`)", path)
		}
		return err
	}
	_, err = cmd.Root().Writer.Write(raw)
	return err
}

func runInventoryValidate(_ context.Context, cmd *cli.Command) error {
	path, mapping, _, err := inventoryTarget(cmd)
	if err != nil {
		return err
	}
	recs, err := source.ReadInventory(path, mapping)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no inventory at %s (run `peek inventory init`)", path)
		}
		return fmt.Errorf("%s: %w", path, err)
	}
	fprintf(cmd.Root().Writer, "ok: %d hosts in %s\n", len(recs), path)
	return nil
}

// renderRecords prints the parsed records of a single inventory file: one host
// with its fields, sorted for stable output. No merge or provenance, unlike
// `hosts list`.
func renderRecords(w io.Writer, path string, recs []inventory.Record) {
	fprintf(w, "# %d hosts (%s)\n", len(recs), path)
	for _, r := range recs {
		name := r.DisplayName()
		if name == "" {
			name = r.ID
		}
		fprintf(w, "\n%s\n", name)
		keys := make([]string, 0, len(r.Fields))
		for k := range r.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fprintf(w, "  %-12s %s\n", k, r.Fields[k])
		}
	}
}
