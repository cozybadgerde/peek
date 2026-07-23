package source

import (
	"strings"
	"testing"
)

func TestParseSSHConfig(t *testing.T) {
	const cfg = `
Host web01
    HostName web01.example.com
    User deploy
    Port 2222
    IdentityFile ~/.ssh/id_web

Host db01
    HostName db01.internal
    User postgres

Host ip-only
    HostName 10.0.0.7

Host bastion
    Port 22

Host *.internal
    User admin
`
	recs, err := parseSSHConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	// The Host alias is discarded; identity/display come from HostName in `host`.
	byHost := map[string]map[string]string{}
	for _, r := range recs {
		byHost[r.Fields["host"]] = r.Fields
	}

	if len(recs) != 4 {
		t.Fatalf("want 4 records, got %d: %v", len(recs), byHost)
	}

	// HostName is parsed verbatim as the host, whether a fqdn or an ip.
	web := byHost["web01.example.com"]
	if web["user"] != "deploy" || web["port"] != "2222" || web["identityfile"] != "~/.ssh/id_web" {
		t.Errorf("web01 fields = %v", web)
	}
	if _, ok := byHost["10.0.0.7"]; !ok {
		t.Error("an ip HostName should be kept verbatim as the host")
	}

	// No port set -> no port field.
	if _, ok := byHost["db01.internal"]["port"]; ok {
		t.Errorf("db01 should have no port: %v", byHost["db01.internal"])
	}

	// No HostName -> host falls back to the alias; default port 22 is omitted.
	bastion := byHost["bastion"]
	if bastion == nil {
		t.Fatalf("bastion host should fall back to the alias, got %v", byHost)
	}
	if _, ok := bastion["port"]; ok {
		t.Errorf("default port 22 should be omitted: %v", bastion)
	}
}

// Several aliases for one HostName each parse to a record sharing that host, so
// the merge collapses them into a single server (identity is the HostName).
func TestParseSSHConfigSharedHostName(t *testing.T) {
	const cfg = `
Host web01 web1 w1
    HostName web01.example.com
`
	recs, err := parseSSHConfig(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(recs) != 3 {
		t.Fatalf("want 3 alias records, got %d", len(recs))
	}
	for _, r := range recs {
		if r.Fields["host"] != "web01.example.com" {
			t.Errorf("host = %q, want web01.example.com", r.Fields["host"])
		}
		if r.CanonicalKey() != "web01.example.com" {
			t.Errorf("key = %q, want web01.example.com (collapses on merge)", r.CanonicalKey())
		}
	}
}

func TestParseSSHConfigEmpty(t *testing.T) {
	recs, err := parseSSHConfig(strings.NewReader(""))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(recs) != 0 {
		t.Errorf("empty config should yield no records, got %v", recs)
	}
}
