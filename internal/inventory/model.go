// Package inventory holds the merged, in-memory view of all servers across
// every configured data source. A server that appears in several sources is
// collapsed into a single entry whose fields are the union of what each source
// knows; conflicts are resolved by source priority and the losing values are
// kept around for provenance display.
package inventory

import (
	"sort"
	"strings"
)

// Attribute is a single field value together with where it came from.
type Attribute struct {
	Value    string
	Source   string
	Priority int
}

// Server is the merged view of one machine across all sources.
type Server struct {
	Key        string               // canonical identity key
	Name       string               // display name
	Attributes map[string]Attribute // winning value per field
	losers     map[string][]Attribute
	sources    []string
}

func newServer(key, name string) *Server {
	return &Server{
		Key:        key,
		Name:       name,
		Attributes: map[string]Attribute{},
		losers:     map[string][]Attribute{},
	}
}

// Canonical field names: peek's connection and identity vocabulary. These are
// the spellings shared with the sibling tool peep, and the keys the merge,
// alias-folding, and connection-template logic agree on. Naming them once keeps
// those sites from drifting apart (a typo would silently break merging).
// FieldName and FieldAddress are derived (see Server.Vars), not stored fields.
const (
	FieldID      = "id"
	FieldHost    = "host"
	FieldIP      = "ip"
	FieldURL     = "url"
	FieldUser    = "user"
	FieldPort    = "port"
	FieldName    = "name"
	FieldAddress = "address"
)

// preferredOrder lists well-known fields that should sort to the top of the
// detail pane; everything else falls back to alphabetical order. The
// descriptive fields (stage…note) are the static vocabulary shared with peep,
// so a host description carries over between the two tools.
var preferredOrder = []string{
	// connection / identity
	FieldHost, FieldIP, FieldUser, FieldPort,
	// descriptive vocabulary, shared with peep
	"stage", "owner", "role", "location", "note",
	// extra descriptors peek also recognizes
	"os", "tags",
}

// Fields returns the server's field names in display order: known fields first
// (in preferredOrder), then the rest alphabetically.
func (s *Server) Fields() []string {
	rank := make(map[string]int, len(preferredOrder))
	for i, f := range preferredOrder {
		rank[f] = i
	}
	keys := make([]string, 0, len(s.Attributes))
	for k := range s.Attributes {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		ri, oki := rank[keys[i]]
		rj, okj := rank[keys[j]]
		if oki && okj {
			return ri < rj
		}
		if oki != okj {
			return oki // known fields before unknown
		}
		return keys[i] < keys[j]
	})
	return keys
}

// Conflicts returns the losing values for a field (lower priority, or a tie
// lost on source name), sorted by priority desc then source. These power the
// muted "also: …" provenance lines.
func (s *Server) Conflicts(field string) []Attribute {
	ls := s.losers[field]
	out := make([]Attribute, len(ls))
	copy(out, ls)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].Source < out[j].Source
	})
	return out
}

// Sources returns the sorted, de-duplicated set of sources that contributed to
// this server.
func (s *Server) Sources() []string {
	out := append([]string(nil), s.sources...)
	sort.Strings(out)
	return out
}

func (s *Server) addSource(name string) {
	for _, n := range s.sources {
		if n == name {
			return
		}
	}
	s.sources = append(s.sources, name)
}

// Vars exposes the server's winning field values (plus name/key) as template
// variables for rendering connection commands. It also derives "address", the
// connection target: the ip if set, otherwise the host. Identity prefers the
// name (host > ip); the connection prefers the pinned address (ip > host).
func (s *Server) Vars() map[string]string {
	m := map[string]string{FieldName: s.Name, "key": s.Key}
	for k, a := range s.Attributes {
		m[k] = a.Value
	}
	if ip := m[FieldIP]; ip != "" {
		m[FieldAddress] = ip
	} else if host := m[FieldHost]; host != "" {
		m[FieldAddress] = host
	}
	return m
}

// Record is one source's partial view of one machine.
type Record struct {
	// ID is an optional explicit identity that overrides the field-based key.
	ID     string
	Fields map[string]string
}

// CanonicalKey is the identity used to merge records, in precedence order:
// explicit id, then host (the hostname, fqdn or short), then ip, then url. The
// most stable identifier available wins; identity prefers the name, never the
// connection address. A record with none of these has no identity and is
// dropped by the merge.
func (r Record) CanonicalKey() string {
	for _, v := range []string{r.ID, r.Fields[FieldHost], r.Fields[FieldIP], r.Fields[FieldURL]} {
		if k := normalizeKey(v); k != "" {
			return k
		}
	}
	return ""
}

// DisplayName is the human label for the record: the most meaningful field,
// host then ip then url. There is no separate name field; the label is always
// derived from what the record actually identifies.
func (r Record) DisplayName() string {
	for _, k := range []string{FieldHost, FieldIP, FieldURL} {
		if v := r.Fields[k]; v != "" {
			return v
		}
	}
	return ""
}

func normalizeKey(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
