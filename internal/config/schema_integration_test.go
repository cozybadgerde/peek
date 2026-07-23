package config

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"testing"

	"github.com/cozybadgerde/peek/internal/theme"
)

// TestSchemaThemeDrift_integration guards the hand-maintained theme enums in
// schema/config.schema.json against the embedded themes: add or rename a theme
// without updating the schema and this fails. It reads the repo's schema file,
// so it crosses the filesystem boundary and is an integration test.
func TestSchemaThemeDrift_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	raw, err := os.ReadFile("../../schema/config.schema.json")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	var doc struct {
		Properties struct {
			Theme struct {
				Enum []string `json:"enum"`
			} `json:"theme"`
		} `json:"properties"`
		Defs struct {
			ConcreteTheme struct {
				Enum []string `json:"enum"`
			} `json:"concreteTheme"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse schema: %v", err)
	}

	themes := theme.List() // sorted

	// concreteTheme (theme_dark/theme_light) is exactly the embedded themes.
	concrete := sortedCopy(doc.Defs.ConcreteTheme.Enum)
	if !reflect.DeepEqual(concrete, themes) {
		t.Errorf("$defs.concreteTheme enum = %v, want %v", concrete, themes)
	}

	// theme is the embedded themes plus the "adaptive" sentinel.
	want := sortedCopy(append(themes, theme.AdaptiveName))
	got := sortedCopy(doc.Properties.Theme.Enum)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("properties.theme enum = %v, want %v", got, want)
	}
}

func sortedCopy(s []string) []string {
	out := append([]string(nil), s...)
	sort.Strings(out)
	return out
}
