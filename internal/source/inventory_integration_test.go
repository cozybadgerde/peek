package source

import (
	"errors"
	"path/filepath"
	"testing"
)

// ScaffoldInventory writes to a real filesystem path, so this is an integration
// test. It also exercises ReadInventory against the scaffolded file.
func TestScaffoldInventory_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	path := filepath.Join(t.TempDir(), "sub", "servers.yaml")

	if got, err := ScaffoldInventory(path, false); err != nil || got != path {
		t.Fatalf("scaffold: got %q, err %v", got, err)
	}

	recs, err := ReadInventory(path, nil)
	if err != nil {
		t.Fatalf("read scaffolded inventory: %v", err)
	}
	if len(recs) != 3 {
		t.Errorf("scaffolded inventory has %d hosts, want 3", len(recs))
	}

	if _, err := ScaffoldInventory(path, false); !errors.Is(err, ErrInventoryExists) {
		t.Errorf("overwrite without force: err = %v, want ErrInventoryExists", err)
	}
	if _, err := ScaffoldInventory(path, true); err != nil {
		t.Errorf("force overwrite: %v", err)
	}
}
