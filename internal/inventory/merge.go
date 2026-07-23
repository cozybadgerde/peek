package inventory

import "sort"

// Inventory is the collection of merged servers, keyed by canonical identity.
//
// It is not safe for concurrent use. In peek this is fine: providers run in
// goroutines but only hand their results back to the single-threaded Bubble Tea
// update loop, which is the only place Add is ever called.
type Inventory struct {
	servers map[string]*Server
}

// New returns an empty inventory.
func New() *Inventory {
	return &Inventory{servers: map[string]*Server{}}
}

// Add merges one record from the named source (with the given priority) into
// the inventory.
//
// Merge rules:
//   - records collapse by CanonicalKey;
//   - a field is the union across sources;
//   - on a value conflict, the higher-priority source wins; ties are broken
//     deterministically by source name (smaller name wins) so the result does
//     not depend on the order results arrive in;
//   - the losing value is retained for provenance display.
func (inv *Inventory) Add(rec Record, source string, priority int) {
	key := rec.CanonicalKey()
	if key == "" {
		return
	}
	s, ok := inv.servers[key]
	if !ok {
		s = newServer(key, rec.DisplayName())
		inv.servers[key] = s
	}
	if s.Name == "" {
		s.Name = rec.DisplayName()
	}
	s.addSource(source)

	for field, val := range rec.Fields {
		if val == "" {
			continue
		}
		s.mergeField(field, Attribute{Value: val, Source: source, Priority: priority})
	}
}

// mergeField folds one incoming value into the field, resolving conflicts: the
// higher-priority source wins, a tie is broken by source name (smaller wins),
// and the losing value is retained for provenance.
func (s *Server) mergeField(field string, inc Attribute) {
	cur, exists := s.Attributes[field]
	if !exists {
		s.Attributes[field] = inc
		return
	}
	if inc.Value == cur.Value {
		// Same value, no conflict. Keep the higher-priority source as the
		// authoritative label.
		if inc.Priority > cur.Priority {
			s.Attributes[field] = inc
		}
		return
	}
	if inc.Priority > cur.Priority ||
		(inc.Priority == cur.Priority && inc.Source < cur.Source) {
		s.losers[field] = append(s.losers[field], cur)
		s.Attributes[field] = inc
	} else {
		s.losers[field] = append(s.losers[field], inc)
	}
}

// Servers returns all merged servers, sorted by display name (then key).
func (inv *Inventory) Servers() []*Server {
	out := make([]*Server, 0, len(inv.servers))
	for _, s := range inv.servers {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// Len reports how many distinct servers have been merged.
func (inv *Inventory) Len() int { return len(inv.servers) }
