package source

import (
	"reflect"
	"testing"
)

func TestParseInventoryServersKey(t *testing.T) {
	recs, err := parseInventory([]byte("servers:\n  - host: web01.example.com\n    ip: 10.0.0.4\n"), nil)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(recs) != 1 || recs[0].Fields["host"] != "web01.example.com" || recs[0].Fields["ip"] != "10.0.0.4" {
		t.Errorf("got %+v", recs)
	}
}

func TestParseInventoryBareList(t *testing.T) {
	recs, err := parseInventory([]byte("- host: db01\n  ip: 10.0.0.10\n"), nil)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(recs) != 1 || recs[0].Fields["host"] != "db01" || recs[0].Fields["ip"] != "10.0.0.10" {
		t.Errorf("got %+v", recs)
	}
}

func TestParseInventoryMalformed(t *testing.T) {
	if _, err := parseInventory([]byte("name: web01\n  bad: : indent"), nil); err == nil {
		t.Fatal("malformed YAML should error")
	}
}

func TestParseInventoryEmpty(t *testing.T) {
	for _, raw := range []string{"", "# just a comment\n", "servers:\n"} {
		recs, err := parseInventory([]byte(raw), nil)
		if err != nil {
			t.Errorf("empty inventory %q should not error: %v", raw, err)
		}
		if len(recs) != 0 {
			t.Errorf("empty inventory %q should yield no records, got %d", raw, len(recs))
		}
	}
}

// A mapping with no `servers:` key (e.g. a map keyed by hostname) parses as
// valid YAML but is the wrong shape. It must error rather than silently produce
// an empty inventory.
func TestParseInventoryWrongShapeErrors(t *testing.T) {
	cases := map[string]string{
		"map keyed by host":  "web01:\n  host: web01.example.com\n",
		"servers not a list": "servers: nope\n",
		"top-level scalar":   "just a string\n",
		"non-mapping entry":  "- web01\n- db01\n",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parseInventory([]byte(raw), nil); err == nil {
				t.Errorf("shape %q should error, got nil", raw)
			}
		})
	}
}

func TestRecordsStringifyScalarsAndLists(t *testing.T) {
	items := []map[string]any{
		{"host": "web01", "port": 2222, "tags": []any{"edge", "public"}},
	}
	got := records(items, nil)
	if len(got) != 1 {
		t.Fatalf("want 1 record, got %d", len(got))
	}
	want := map[string]string{"host": "web01", "port": "2222", "tags": "edge, public"}
	if !reflect.DeepEqual(got[0].Fields, want) {
		t.Errorf("fields = %v, want %v", got[0].Fields, want)
	}
}

func TestRecordsAppliesMapping(t *testing.T) {
	items := []map[string]any{{"hostname": "web01", "ipaddr": "10.0.0.4", "drop": "x"}}
	got := records(items, map[string]string{"host": "hostname", "ip": "ipaddr"})
	want := map[string]string{"host": "web01", "ip": "10.0.0.4"}
	if !reflect.DeepEqual(got[0].Fields, want) {
		t.Errorf("fields = %v, want %v", got[0].Fields, want)
	}
}
