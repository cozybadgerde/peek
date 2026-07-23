package main

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "update golden files")

// TestListCommand_integration runs `peek list` over the manual-review fixtures
// and locks the rendered output against a golden file. It is the only test that
// exercises the whole pipeline wired together: config.Load -> source.Build ->
// source.Collect -> inventory merge -> renderInventory. The fixtures cover
// merge-by-host, merge-by-ip, ssh-alias collapse, explicit-id bridging, priority
// conflicts with "also:" provenance, and connection_order ordering.
//
// The committed fixture config (tests/fixtures/config.toml) uses repo-relative
// source paths, so the test chdir's to the repo root and runs the exact command
// the config's header documents — the test and manual review share one config
// verbatim, with no copy to drift from. Run `go test ./cmd/peek -run List
// -update` to regenerate the golden file after an intentional output change.
func TestListCommand_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	// Resolve the golden path before chdir, while CWD is still the package dir.
	golden, err := filepath.Abs(filepath.Join("testdata", "list.golden"))
	if err != nil {
		t.Fatal(err)
	}

	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(repoRoot)

	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf
	args := []string{"peek", "--config", "tests/fixtures/config.toml", "list"}
	if err := cmd.Run(context.Background(), args); err != nil {
		t.Fatalf("run list: %v", err)
	}

	if *update {
		if err := os.MkdirAll(filepath.Dir(golden), 0o750); err != nil {
			t.Fatalf("mkdir testdata: %v", err)
		}
		if err := os.WriteFile(golden, buf.Bytes(), 0o600); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}

	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read golden (run with -update to create it): %v", err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("list output mismatch (run with -update to refresh):\n--- got ---\n%s\n--- want ---\n%s", buf.String(), want)
	}
}
