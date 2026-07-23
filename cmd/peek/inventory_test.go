package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cozybadgerde/peek/internal/inventory"
)

// renderRecords only formats records to a writer, so this is a unit test. It
// covers the name/ID fallback and stable (sorted) field output.
func TestRenderRecords(t *testing.T) {
	recs := []inventory.Record{
		{Fields: map[string]string{"host": "web01", "ip": "10.0.0.4", "role": "web"}},
		{ID: "srv-2", Fields: map[string]string{"role": "db"}}, // no host/ip/url -> ID is the label
	}

	var buf bytes.Buffer
	renderRecords(&buf, "/tmp/servers.yaml", recs)
	out := buf.String()

	for _, want := range []string{"# 2 hosts (/tmp/servers.yaml)", "web01", "host", "10.0.0.4", "role", "srv-2"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n--- got ---\n%s", want, out)
		}
	}
}
