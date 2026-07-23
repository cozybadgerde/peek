package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/source"
)

// runCmd drives the assembled command tree with an in-memory writer.
func runCmd(args ...string) (string, error) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf
	err := cmd.Run(context.Background(), append([]string{"peek"}, args...))
	return buf.String(), err
}

// `config init` writes to disk, so the clobber-protection wiring (the --force
// flag and the "(use --force)" hint) crosses the filesystem boundary and is an
// integration test.
func TestConfigInitCommand_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	path := filepath.Join(t.TempDir(), "config.toml")

	out, err := runCmd("--config", path, "config", "init")
	if err != nil {
		t.Fatalf("first init: %v", err)
	}
	if !strings.Contains(out, "wrote") {
		t.Errorf("first init output = %q, want a wrote line", out)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config not written: %v", err)
	}

	// A second init without --force must refuse and point at --force.
	_, err = runCmd("--config", path, "config", "init")
	if err == nil {
		t.Fatal("second init without --force should refuse")
	}
	if !errors.Is(err, config.ErrConfigExists) {
		t.Errorf("err = %v, want ErrConfigExists", err)
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Errorf("err = %q, want a --force hint", err)
	}

	// With --force it overwrites cleanly.
	if _, err := runCmd("--config", path, "config", "init", "--force"); err != nil {
		t.Errorf("forced init: %v", err)
	}
}

func TestInventoryInitCommand_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "servers.yaml")
	// Point --config at a nonexistent file so config discovery yields the
	// built-in defaults, isolating the test from any real config on the machine.
	noConfig := filepath.Join(dir, "absent.toml")

	out, err := runCmd("--config", noConfig, "inventory", "--path", path, "init")
	if err != nil {
		t.Fatalf("first init: %v", err)
	}
	if !strings.Contains(out, "wrote") {
		t.Errorf("first init output = %q, want a wrote line", out)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("inventory not written: %v", err)
	}

	_, err = runCmd("--config", noConfig, "inventory", "--path", path, "init")
	if err == nil {
		t.Fatal("second init without --force should refuse")
	}
	if !errors.Is(err, source.ErrInventoryExists) {
		t.Errorf("err = %v, want ErrInventoryExists", err)
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Errorf("err = %q, want a --force hint", err)
	}

	if _, err := runCmd("--config", noConfig, "inventory", "--path", path, "init", "--force"); err != nil {
		t.Errorf("forced init: %v", err)
	}
}
