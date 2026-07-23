// Package source turns configured data sources into Providers that fetch
// records about servers. Providers are deliberately tiny so new source types
// (Ansible inventory, cloud inventories…) are cheap to add later.
package source

import (
	"context"
	"fmt"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/inventory"
)

// Provider fetches records from one data source. Fetch may be slow (an API
// call); peek runs every provider concurrently and merges results as they
// arrive, so a slow source never blocks the rest.
type Provider interface {
	Name() string
	Priority() int
	Fetch(ctx context.Context) ([]inventory.Record, error)
}

// base carries the fields every provider shares.
type base struct {
	name     string
	priority int
}

func (b base) Name() string  { return b.name }
func (b base) Priority() int { return b.priority }

// Source types Build understands. KnownTypes and the Build switch are their only
// consumers; naming them here keeps the two in sync.
const (
	typeSSHConfig = "ssh_config"
	typeYAML      = "yaml"
)

// KnownTypes lists the source types Build understands, for validation and help
// text. Keep it in sync with the Build switch below — Build stays the only place
// that dispatches on type; this is just the vocabulary.
func KnownTypes() []string {
	return []string{typeSSHConfig, typeYAML}
}

// Build constructs the providers described by the config.
func Build(cfg *config.Config) ([]Provider, error) {
	var ps []Provider
	for _, sc := range cfg.Sources {
		b := base{name: sc.Name, priority: sc.Priority}
		var p Provider
		switch sc.Type {
		case typeSSHConfig:
			p = &sshConfigProvider{base: b, path: sc.Path}
		case typeYAML:
			p = &yamlProvider{base: b, path: sc.Path, mapping: sc.Map}
		default:
			return nil, fmt.Errorf("source %q: unknown type %q", sc.Name, sc.Type)
		}
		ps = append(ps, p)
	}
	return ps, nil
}

// Accepted field aliases, folded to their canonical key. Matches peep's
// vocabulary so host descriptions carry between the two tools.
const (
	aliasHostname  = "hostname"
	aliasIPAddress = "ip_address"
)

// canonicalField normalizes a field alias to peek's canonical key, matching
// peep's vocabulary: hostname -> host, ip_address -> ip. Other keys pass
// through unchanged.
func canonicalField(key string) string {
	switch key {
	case aliasHostname:
		return inventory.FieldHost
	case aliasIPAddress:
		return inventory.FieldIP
	default:
		return key
	}
}

// mapRecord builds a Record from a source's raw string fields, applying the
// optional target->sourceKey mapping. The special target "id" sets an explicit
// identity; "name" is dropped (peek has no name field); every other key becomes
// a field, with aliases folded to their canonical name (hostname->host,
// ip_address->ip). Identity itself is derived later from host/ip/url (see
// Record.CanonicalKey). With no mapping the native keys pass through.
func mapRecord(raw map[string]string, mapping map[string]string) inventory.Record {
	rec := inventory.Record{Fields: map[string]string{}}
	set := func(target, v string) {
		if v == "" {
			return
		}
		switch target {
		case inventory.FieldID:
			rec.ID = v
			return
		case inventory.FieldName:
			// peek has no name field; identity and the label come from
			// host/ip/url. Ignore it so a stray `name:` is not rendered.
			return
		}
		canon := canonicalField(target)
		// The canonical key always wins; an alias only fills it when unset, so
		// `host` beats `hostname` regardless of map iteration order.
		if canon == target {
			rec.Fields[canon] = v
		} else if _, exists := rec.Fields[canon]; !exists {
			rec.Fields[canon] = v
		}
	}
	if len(mapping) == 0 {
		// Pass native keys through, treating id as identity.
		for k, v := range raw {
			set(k, v)
		}
	} else {
		// Explicit projection: only mapped targets survive.
		for target, src := range mapping {
			set(target, raw[src])
		}
	}
	return rec
}
