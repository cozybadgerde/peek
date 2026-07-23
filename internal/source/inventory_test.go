package source

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cozybadgerde/peek/internal/config"
)

func TestResolveInventory(t *testing.T) {
	yamlSrc := config.SourceConfig{Type: "yaml", Name: "inv", Path: "/data/servers.yaml", Map: map[string]string{"name": "hostname"}}
	ssh := config.SourceConfig{Type: "ssh_config", Path: "/etc/ssh/config"}

	t.Run("flag overrides; unconfigured path has no source", func(t *testing.T) {
		cfg := &config.Config{Sources: []config.SourceConfig{yamlSrc}}
		path, src, err := ResolveInventory(cfg, "/custom.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if path != "/custom.yaml" || src != nil {
			t.Errorf("path=%q src=%+v, want /custom.yaml and nil source", path, src)
		}
	})

	t.Run("flag matching a configured source carries its mapping", func(t *testing.T) {
		cfg := &config.Config{Sources: []config.SourceConfig{yamlSrc}}
		path, src, err := ResolveInventory(cfg, "/data/servers.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if path != "/data/servers.yaml" || src == nil || src.Map["name"] != "hostname" {
			t.Errorf("expected matched source with mapping, got path=%q src=%+v", path, src)
		}
	})

	t.Run("single yaml source is used", func(t *testing.T) {
		cfg := &config.Config{Sources: []config.SourceConfig{ssh, yamlSrc}}
		path, src, err := ResolveInventory(cfg, "")
		if err != nil {
			t.Fatal(err)
		}
		if path != "/data/servers.yaml" || src == nil {
			t.Errorf("path=%q src=%+v", path, src)
		}
	})

	t.Run("no yaml source falls to the default", func(t *testing.T) {
		cfg := &config.Config{Sources: []config.SourceConfig{ssh}}
		path, src, err := ResolveInventory(cfg, "")
		if err != nil {
			t.Fatal(err)
		}
		if path != DefaultInventoryPath() || src != nil {
			t.Errorf("path=%q src=%+v, want default and nil", path, src)
		}
	})

	t.Run("multiple yaml sources are ambiguous", func(t *testing.T) {
		cfg := &config.Config{Sources: []config.SourceConfig{yamlSrc, {Type: "yaml", Path: "/other.yaml"}}}
		if _, _, err := ResolveInventory(cfg, ""); err == nil {
			t.Error("expected an ambiguity error for multiple yaml sources")
		}
	})
}

func TestDefaultInventoryPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if got, want := DefaultInventoryPath(), filepath.Join("/xdg", "peek", "servers.yaml"); got != want {
		t.Errorf("DefaultInventoryPath() = %q, want %q", got, want)
	}
}

func TestReadInventoryMissingFileErrors(t *testing.T) {
	_, err := ReadInventory(filepath.Join(t.TempDir(), "nope.yaml"), nil)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want os.ErrNotExist", err)
	}
}
