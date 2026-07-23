package source

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func writeYAML(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "servers.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestYAMLProviderFetch_integration is a smoke test that Fetch reads a real file
// off disk and parses it. The parsing rules themselves (servers key vs bare
// list, mapping/projection, scalar+list stringify) are unit-tested against
// parseInventory/records in yaml_test.go; this only covers the filesystem
// boundary the unit tests cannot.
func TestYAMLProviderFetch_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	path := writeYAML(t, "servers:\n  - host: web01.example.com\n    ip: 10.0.0.4\n")
	p := &yamlProvider{base: base{name: "inv"}, path: path}
	recs, err := p.Fetch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].Fields["host"] != "web01.example.com" {
		t.Fatalf("want a single web01 record, got %+v", recs)
	}
}

// TestYAMLProviderMissingFile_integration: a missing inventory file is not an
// error, it just contributes nothing.
func TestYAMLProviderMissingFile_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	p := &yamlProvider{base: base{name: "inv"}, path: filepath.Join(t.TempDir(), "absent.yaml")}
	recs, err := p.Fetch(context.Background())
	if err != nil {
		t.Errorf("missing file should not error, got %v", err)
	}
	if recs != nil {
		t.Errorf("missing file should yield nil records, got %v", recs)
	}
}
