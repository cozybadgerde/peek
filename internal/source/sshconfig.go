package source

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/cozybadgerde/peek/internal/inventory"
	sshcfg "github.com/kevinburke/ssh_config"
)

// sshConfigProvider reads an OpenSSH client config (~/.ssh/config) and turns
// each concrete Host alias into a record. This is the zero-config source that
// makes peek useful on first run.
type sshConfigProvider struct {
	base
	path string
}

func (p *sshConfigProvider) Fetch(ctx context.Context) ([]inventory.Record, error) {
	f, err := os.Open(p.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // no ssh config is fine, just contribute nothing
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return parseSSHConfig(f)
}

// parseSSHConfig turns an OpenSSH client config into records: each concrete
// Host alias becomes one record, with HostName/User/Port/IdentityFile mapped
// onto fields (a missing HostName falls back to the alias, and the default
// port 22 is omitted). Wildcard/negated patterns configure groups, not hosts,
// so they are skipped.
func parseSSHConfig(r io.Reader) ([]inventory.Record, error) {
	cfg, err := sshcfg.Decode(r)
	if err != nil {
		return nil, err
	}

	var recs []inventory.Record
	seen := map[string]bool{}
	for _, host := range cfg.Hosts {
		for _, pat := range host.Patterns {
			alias := pat.String()
			// Skip wildcard/negated patterns — they configure groups, not hosts.
			if alias == "" || strings.ContainsAny(alias, "*?!") || seen[alias] {
				continue
			}
			seen[alias] = true
			// The Host alias is a local nickname (and may be a wildcard or a
			// list), so it is discarded: identity and display both come from the
			// HostName in `host`. Aliases sharing one HostName collapse to one
			// server.
			recs = append(recs, inventory.Record{Fields: fieldsFromAlias(cfg, alias)})
		}
	}
	return recs, nil
}

// fieldsFromAlias maps one ssh_config Host alias onto peek's fields: HostName
// (falling back to the alias) becomes host, with User and a non-default Port and
// IdentityFile carried over when set.
func fieldsFromAlias(cfg *sshcfg.Config, alias string) map[string]string {
	fields := map[string]string{}
	if v, _ := cfg.Get(alias, "HostName"); v != "" {
		fields[inventory.FieldHost] = v
	} else {
		fields[inventory.FieldHost] = alias
	}
	if v, _ := cfg.Get(alias, "User"); v != "" {
		fields[inventory.FieldUser] = v
	}
	if v, _ := cfg.Get(alias, "Port"); v != "" && v != "22" {
		fields[inventory.FieldPort] = v
	}
	if v, _ := cfg.Get(alias, "IdentityFile"); v != "" {
		fields["identityfile"] = v
	}
	return fields
}
