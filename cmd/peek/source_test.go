package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cozybadgerde/peek/internal/config"
)

// renderSources only formats configured sources to a writer, so this is a unit
// test.
func TestRenderSources(t *testing.T) {
	sources := []config.SourceConfig{
		{Type: "ssh_config", Name: "ssh_config", Priority: 10, Path: "/home/u/.ssh/config"},
		{Type: "yaml", Name: "servers", Priority: 20}, // no path
	}

	var buf bytes.Buffer
	renderSources(&buf, sources)
	out := buf.String()

	for _, want := range []string{
		"# 2 sources",
		"ssh_config",
		"type       ssh_config",
		"priority   10",
		"path       /home/u/.ssh/config",
		"servers",
		"priority   20",
		"path       -", // empty path renders as a dash
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n--- got ---\n%s", want, out)
		}
	}
}

// With no sources configured, only the count header is printed.
func TestRenderSourcesEmpty(t *testing.T) {
	var buf bytes.Buffer
	renderSources(&buf, nil)
	if got := strings.TrimSpace(buf.String()); got != "# 0 sources" {
		t.Errorf("empty render = %q, want %q", got, "# 0 sources")
	}
}
