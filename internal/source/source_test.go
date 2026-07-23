package source

import (
	"reflect"
	"testing"

	"github.com/cozybadgerde/peek/internal/config"
)

func TestMapRecordNoMappingPassesKeysThrough(t *testing.T) {
	got := mapRecord(map[string]string{"host": "web01", "ip": "10.0.0.4", "role": "web"}, nil)
	if got.ID != "" {
		t.Errorf("id = %q, want empty", got.ID)
	}
	want := map[string]string{"host": "web01", "ip": "10.0.0.4", "role": "web"}
	if !reflect.DeepEqual(got.Fields, want) {
		t.Errorf("fields = %v, want %v", got.Fields, want)
	}
}

func TestMapRecordAliasNormalization(t *testing.T) {
	cases := []struct {
		name string
		raw  map[string]string
		want map[string]string
	}{
		{"hostname -> host", map[string]string{"hostname": "db"}, map[string]string{"host": "db"}},
		{"ip_address -> ip", map[string]string{"ip_address": "10.0.0.1"}, map[string]string{"ip": "10.0.0.1"}},
		{"host beats hostname", map[string]string{"host": "h", "hostname": "hn"}, map[string]string{"host": "h"}},
		{"ip beats ip_address", map[string]string{"ip": "1.1.1.1", "ip_address": "2.2.2.2"}, map[string]string{"ip": "1.1.1.1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := mapRecord(tc.raw, nil).Fields; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("fields = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMapRecordDropsName(t *testing.T) {
	got := mapRecord(map[string]string{"name": "ignore me", "host": "web01"}, nil)
	if _, ok := got.Fields["name"]; ok {
		t.Error("a name key should be dropped, not rendered as a field")
	}
	if got.Fields["host"] != "web01" {
		t.Errorf("host = %q, want web01", got.Fields["host"])
	}
}

func TestMapRecordExplicitID(t *testing.T) {
	got := mapRecord(map[string]string{"id": "srv-1", "host": "web01", "x": "y"}, nil)
	if got.ID != "srv-1" {
		t.Errorf("id = %q, want srv-1", got.ID)
	}
	if _, ok := got.Fields["id"]; ok {
		t.Error("id should set identity, not appear as a field")
	}
	if got.Fields["host"] != "web01" || got.Fields["x"] != "y" {
		t.Errorf("fields = %v, want host=web01 x=y", got.Fields)
	}
}

func TestMapRecordProjectionDropsUnmapped(t *testing.T) {
	raw := map[string]string{"hostname": "web01", "ipaddr": "10.0.0.4", "extra": "drop"}
	got := mapRecord(raw, map[string]string{"host": "hostname", "ip": "ipaddr"})
	want := map[string]string{"host": "web01", "ip": "10.0.0.4"}
	if !reflect.DeepEqual(got.Fields, want) {
		t.Errorf("fields = %v, want %v (only mapped targets survive)", got.Fields, want)
	}
}

func TestMapRecordProjectionNormalizesAliasTarget(t *testing.T) {
	// An alias used as a map target folds to its canonical field.
	got := mapRecord(map[string]string{"fqdn": "web01"}, map[string]string{"hostname": "fqdn"})
	want := map[string]string{"host": "web01"}
	if !reflect.DeepEqual(got.Fields, want) {
		t.Errorf("fields = %v, want %v", got.Fields, want)
	}
}

func TestBuild(t *testing.T) {
	cfg := &config.Config{Sources: []config.SourceConfig{
		{Type: "ssh_config", Name: "ssh", Priority: 10, Path: "/x"},
		{Type: "yaml", Name: "inv", Priority: 20, Path: "/y"},
	}}

	ps, err := Build(cfg)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(ps) != 2 {
		t.Fatalf("want 2 providers, got %d", len(ps))
	}
	if ps[0].Name() != "ssh" || ps[0].Priority() != 10 {
		t.Errorf("provider 0 = %s/%d, want ssh/10", ps[0].Name(), ps[0].Priority())
	}
	if ps[1].Name() != "inv" || ps[1].Priority() != 20 {
		t.Errorf("provider 1 = %s/%d, want inv/20", ps[1].Name(), ps[1].Priority())
	}
}

func TestBuildUnknownType(t *testing.T) {
	cfg := &config.Config{Sources: []config.SourceConfig{{Type: "mystery", Name: "x"}}}
	if _, err := Build(cfg); err == nil {
		t.Fatal("an unknown source type should error")
	}
}
