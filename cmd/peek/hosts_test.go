package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/inventory"
)

// renderInventory only formats an in-memory inventory to a writer, so this is
// a unit test. Connections are left empty to keep it focused on the
// server/field/provenance layout.
func TestRenderInventory(t *testing.T) {
	inv := inventory.New()
	inv.Add(inventory.Record{Fields: map[string]string{"host": "web01", "role": "web"}}, "ssh_config", 1)

	var buf bytes.Buffer
	renderInventory(&buf, &config.Config{}, inv)
	out := buf.String()

	for _, want := range []string{"# 1 servers", "web01", "[ssh_config]", "role", "web  (ssh_config)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n--- got ---\n%s", want, out)
		}
	}
}

// The connection block renders each applicable method's command and marks the
// first one (the connection_order default) with an arrow; later methods are
// unmarked. This is the i==0 branch TestRenderInventory leaves uncovered.
func TestRenderInventoryMarksDefaultConnection(t *testing.T) {
	inv := inventory.New()
	// host -> address makes the ssh preset apply; url makes the web preset apply.
	inv.Add(inventory.Record{Fields: map[string]string{"host": "web01", "url": "https://web01"}}, "ssh_config", 1)

	var buf bytes.Buffer
	renderInventory(&buf, config.Default(), inv)
	out := buf.String()

	if !strings.Contains(out, "ssh web01") {
		t.Errorf("ssh command not rendered\n--- got ---\n%s", out)
	}

	var defaultLine, webLine string
	for _, ln := range strings.Split(out, "\n") {
		if strings.Contains(ln, "(->)") {
			defaultLine = ln
		}
		if strings.Contains(ln, "https://web01") {
			webLine = ln
		}
	}
	if !strings.Contains(defaultLine, "ssh") {
		t.Errorf("default marker should sit on the ssh method, got %q", defaultLine)
	}
	if webLine == "" {
		t.Errorf("web method command not rendered\n--- got ---\n%s", out)
	}
	if strings.Contains(webLine, "(->)") {
		t.Errorf("non-default web method should not be marked, got %q", webLine)
	}
}
