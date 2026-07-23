package inventory

import "testing"

// Vars exposes the winning field values plus name/key/address for templates.
func TestServerVars(t *testing.T) {
	inv := New()
	inv.Add(Record{Fields: map[string]string{"host": "web01", "ip": "10.0.0.4", "user": "deploy"}}, "ssh", 10)
	s := inv.Servers()[0]

	vars := s.Vars()
	if vars["host"] != "web01" || vars["ip"] != "10.0.0.4" || vars["user"] != "deploy" {
		t.Errorf("field vars = %v", vars)
	}
	// address prefers the ip (the pinned connection target).
	if vars["address"] != "10.0.0.4" {
		t.Errorf("address should prefer ip, got %q", vars["address"])
	}
	// name is the display label, derived from host.
	if vars["name"] != "web01" {
		t.Errorf("vars should include name, got %v", vars)
	}
	if vars["key"] == "" {
		t.Errorf("vars should include key, got %v", vars)
	}
}

// address falls back to host when no ip is pinned.
func TestVarsAddressFallsBackToHost(t *testing.T) {
	inv := New()
	inv.Add(Record{Fields: map[string]string{"host": "web01.example.com"}}, "ssh", 10)
	if got := inv.Servers()[0].Vars()["address"]; got != "web01.example.com" {
		t.Errorf("address = %q, want the host", got)
	}
}

// CanonicalKey follows the identity precedence id > host > ip > url, lowercased,
// and is empty when none of those are present.
func TestCanonicalKeyPrecedence(t *testing.T) {
	cases := []struct {
		name string
		rec  Record
		want string
	}{
		{"id wins", Record{ID: "SRV-1", Fields: map[string]string{"host": "web01", "ip": "10.0.0.4"}}, "srv-1"},
		{"host over ip", Record{Fields: map[string]string{"host": "Web01", "ip": "10.0.0.4"}}, "web01"},
		{"ip over url", Record{Fields: map[string]string{"ip": "10.0.0.4", "url": "https://x"}}, "10.0.0.4"},
		{"url last", Record{Fields: map[string]string{"url": "https://Grafana"}}, "https://grafana"},
		{"none is empty", Record{Fields: map[string]string{"role": "web"}}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rec.CanonicalKey(); got != tc.want {
				t.Errorf("CanonicalKey() = %q, want %q", got, tc.want)
			}
		})
	}
}

// DisplayName derives the label from host > ip > url.
func TestDisplayName(t *testing.T) {
	cases := []struct {
		name string
		rec  Record
		want string
	}{
		{"host preferred", Record{Fields: map[string]string{"host": "web01.example.com", "ip": "10.0.0.4"}}, "web01.example.com"},
		{"ip fallback", Record{Fields: map[string]string{"ip": "10.0.0.4"}}, "10.0.0.4"},
		{"url fallback", Record{Fields: map[string]string{"url": "https://grafana"}}, "https://grafana"},
		{"none is empty", Record{Fields: map[string]string{}}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.rec.DisplayName(); got != tc.want {
				t.Errorf("DisplayName() = %q, want %q", got, tc.want)
			}
		})
	}
}
