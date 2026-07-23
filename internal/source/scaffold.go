package source

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed builtin/servers.yaml
var builtinFS embed.FS

// ErrInventoryExists is returned by ScaffoldInventory when the target file
// already exists and overwriting was not requested.
var ErrInventoryExists = errors.New("inventory already exists")

// ScaffoldInventory writes the embedded example inventory to path, creating
// parent directories as needed. It refuses to overwrite an existing file unless
// force is set, returning ErrInventoryExists. It returns the path written.
func ScaffoldInventory(path string, force bool) (string, error) {
	if !force {
		switch _, err := os.Stat(path); {
		case err == nil:
			return path, fmt.Errorf("%s: %w", path, ErrInventoryExists)
		case !os.IsNotExist(err):
			return path, fmt.Errorf("checking %s: %w", path, err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return path, fmt.Errorf("creating inventory dir: %w", err)
	}
	raw, err := builtinFS.ReadFile("builtin/servers.yaml")
	if err != nil {
		panic(fmt.Sprintf("source: missing builtin inventory: %v", err))
	}
	// 0600: the inventory is the user's own and needs no group/other access.
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return path, fmt.Errorf("writing inventory %s: %w", path, err)
	}
	return path, nil
}
