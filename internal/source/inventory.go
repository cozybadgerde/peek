package source

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/inventory"
)

// DefaultInventoryPath is the conventional location for a hand-authored YAML
// inventory, alongside peek's config (Dir/servers.yaml).
func DefaultInventoryPath() string {
	return filepath.Join(config.Dir(), "servers.yaml")
}

// ResolveInventory decides which YAML inventory file the inventory commands act
// on, and returns the configured yaml source that owns it (nil when the path is
// not configured). Precedence: an explicit flag, then the single configured
// yaml source, then the conventional default. Multiple yaml sources are
// ambiguous and require the flag.
func ResolveInventory(cfg *config.Config, flag string) (string, *config.SourceConfig, error) {
	yamls := yamlSources(cfg)
	if flag != "" {
		for _, s := range yamls {
			if s.Path == flag {
				return flag, s, nil
			}
		}
		return flag, nil, nil
	}
	switch len(yamls) {
	case 0:
		return DefaultInventoryPath(), nil, nil
	case 1:
		return yamls[0].Path, yamls[0], nil
	default:
		return "", nil, fmt.Errorf("config has %d yaml sources; pass --path to choose one", len(yamls))
	}
}

func yamlSources(cfg *config.Config) []*config.SourceConfig {
	var out []*config.SourceConfig
	for i := range cfg.Sources {
		if cfg.Sources[i].Type == typeYAML {
			out = append(out, &cfg.Sources[i])
		}
	}
	return out
}

// ReadInventory reads and parses a YAML inventory file into records. Unlike the
// yaml source's best-effort Fetch, a missing file is an error here: the
// inventory commands act on a specific file the user named or configured.
func ReadInventory(path string, mapping map[string]string) ([]inventory.Record, error) {
	// #nosec G304 -- path is the user's own inventory (configured or --path).
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseInventory(raw, mapping)
}
