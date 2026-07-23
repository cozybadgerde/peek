package inventory

import "testing"

func TestUnionOfFields(t *testing.T) {
	inv := New()
	inv.Add(Record{Fields: map[string]string{"host": "web01", "ip": "10.0.0.4", "user": "deploy"}}, "ssh_config", 10)
	inv.Add(Record{Fields: map[string]string{"host": "web01", "os": "debian 12"}}, "api", 50)

	if inv.Len() != 1 {
		t.Fatalf("expected 1 merged server, got %d", inv.Len())
	}
	s := inv.Servers()[0]
	for field, want := range map[string]string{
		"ip":   "10.0.0.4",
		"user": "deploy",
		"os":   "debian 12",
	} {
		if got := s.Attributes[field].Value; got != want {
			t.Errorf("field %q = %q, want %q", field, got, want)
		}
	}
	if srcs := s.Sources(); len(srcs) != 2 {
		t.Errorf("expected 2 contributing sources, got %v", srcs)
	}
}

func TestPriorityWinsAndKeepsLoser(t *testing.T) {
	inv := New()
	// Same machine (merged by explicit id) with a conflicting ip; lower priority
	// reports first…
	inv.Add(Record{ID: "web01", Fields: map[string]string{"ip": "10.0.0.9"}}, "ssh_config", 10)
	// …then a higher-priority source disagrees.
	inv.Add(Record{ID: "web01", Fields: map[string]string{"ip": "10.0.0.4"}}, "api", 50)

	s := inv.Servers()[0]
	if got := s.Attributes["ip"]; got.Value != "10.0.0.4" || got.Source != "api" {
		t.Fatalf("winner = %+v, want value 10.0.0.4 from api", got)
	}
	conflicts := s.Conflicts("ip")
	if len(conflicts) != 1 || conflicts[0].Value != "10.0.0.9" || conflicts[0].Source != "ssh_config" {
		t.Fatalf("conflicts = %+v, want one 10.0.0.9 from ssh_config", conflicts)
	}
}

// The winner must not depend on the order results arrive in.
func TestPriorityIsOrderIndependent(t *testing.T) {
	build := func(first string) *Server {
		inv := New()
		if first == "high" {
			inv.Add(Record{ID: "db", Fields: map[string]string{"ip": "high"}}, "api", 50)
			inv.Add(Record{ID: "db", Fields: map[string]string{"ip": "low"}}, "ssh_config", 10)
		} else {
			inv.Add(Record{ID: "db", Fields: map[string]string{"ip": "low"}}, "ssh_config", 10)
			inv.Add(Record{ID: "db", Fields: map[string]string{"ip": "high"}}, "api", 50)
		}
		return inv.Servers()[0]
	}
	if a, b := build("high"), build("low"); a.Attributes["ip"].Value != b.Attributes["ip"].Value {
		t.Fatalf("winner depends on arrival order: %q vs %q", a.Attributes["ip"].Value, b.Attributes["ip"].Value)
	}
	if got := build("high").Attributes["ip"].Value; got != "high" {
		t.Errorf("higher priority should win regardless of order, got %q", got)
	}
}

// Equal priority, different values → deterministic tie-break by source name.
func TestEqualPriorityTieBreak(t *testing.T) {
	inv := New()
	inv.Add(Record{Fields: map[string]string{"host": "x", "ip": "2.2.2.2"}}, "zeta", 20)
	inv.Add(Record{Fields: map[string]string{"host": "x", "ip": "1.1.1.1"}}, "alpha", 20)
	s := inv.Servers()[0]
	if got := s.Attributes["ip"].Source; got != "alpha" {
		t.Errorf("tie should go to smaller source name, winner source = %q", got)
	}
}

// Explicit ID merges records that resolve to different hosts.
func TestExplicitIDMerges(t *testing.T) {
	inv := New()
	inv.Add(Record{ID: "srv-1", Fields: map[string]string{"host": "web01", "user": "deploy"}}, "yaml", 10)
	inv.Add(Record{ID: "srv-1", Fields: map[string]string{"host": "web01.example.com", "os": "alpine"}}, "api", 20)
	if inv.Len() != 1 {
		t.Fatalf("records with same id should merge, got %d servers", inv.Len())
	}
}

// A record with no id/host/ip/url has no identity and is dropped.
func TestRecordWithoutIdentityDropped(t *testing.T) {
	inv := New()
	inv.Add(Record{Fields: map[string]string{"role": "web"}}, "yaml", 10)
	if inv.Len() != 0 {
		t.Errorf("identity-less record should be dropped, got %d servers", inv.Len())
	}
}

func TestFieldDisplayOrder(t *testing.T) {
	inv := New()
	inv.Add(Record{Fields: map[string]string{"zebra": "z", "host": "h", "stage": "prod", "alpha": "a"}}, "s", 1)
	got := inv.Servers()[0].Fields()
	// A connection field (host) then a shared descriptive field (stage) are both
	// known and must precede the alphabetical rest.
	if got[0] != "host" || got[1] != "stage" {
		t.Fatalf("known fields should sort first, got %v", got)
	}
	if got[2] != "alpha" || got[3] != "zebra" {
		t.Fatalf("unknown fields should be alphabetical, got %v", got)
	}
}
