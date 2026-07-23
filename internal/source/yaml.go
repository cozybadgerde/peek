package source

import (
	"context"
	"fmt"
	"os"

	"github.com/cozybadgerde/peek/internal/inventory"
	"gopkg.in/yaml.v3"
)

// errInventoryShape explains the two accepted inventory layouts. It fronts the
// errors for a document that parses as valid YAML but is the wrong shape (e.g. a
// map keyed by hostname), which would otherwise yield an empty inventory with no
// hint why.
const errInventoryShape = "inventory must be a YAML list of hosts, " +
	"or a mapping with a `servers:` list"

// yamlProvider reads a plain YAML inventory. The file may be either a top-level
// list of server maps, or a document with a `servers:` key holding that list.
// Each map's keys become fields; `name` and `id` set the identity.
type yamlProvider struct {
	base
	path    string
	mapping map[string]string
}

func (p *yamlProvider) Fetch(ctx context.Context) ([]inventory.Record, error) {
	raw, err := os.ReadFile(p.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return parseInventory(raw, p.mapping)
}

// parseInventory parses YAML inventory bytes into records. The document may be
// either a top-level list of server maps, or a mapping with a `servers:` key
// holding that list. An empty document yields no records. Any other valid-YAML
// shape (e.g. a map keyed by hostname, or a `servers` value that is not a list)
// is an error rather than a silently empty inventory.
func parseInventory(raw []byte, mapping map[string]string) ([]inventory.Record, error) {
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}

	switch v := doc.(type) {
	case nil:
		// Empty file or all comments: a valid, empty inventory.
		return nil, nil
	case []any:
		items, err := toMaps(v)
		if err != nil {
			return nil, err
		}
		return records(items, mapping), nil
	case map[string]any:
		servers, ok := v["servers"]
		if !ok {
			return nil, fmt.Errorf("%s", errInventoryShape)
		}
		if servers == nil {
			return nil, nil // explicit but empty `servers:`
		}
		list, ok := servers.([]any)
		if !ok {
			return nil, fmt.Errorf("`servers` must be a list of hosts")
		}
		items, err := toMaps(list)
		if err != nil {
			return nil, err
		}
		return records(items, mapping), nil
	default:
		return nil, fmt.Errorf("%s", errInventoryShape)
	}
}

// toMaps asserts that every element of a server list is a mapping, returning a
// clear error for the offending index otherwise (e.g. a bare string in the
// list). yaml.v3 decodes mappings with string keys into map[string]any.
func toMaps(list []any) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(list))
	for i, e := range list {
		m, ok := e.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("host entry %d is not a mapping", i)
		}
		out = append(out, m)
	}
	return out, nil
}

func records(items []map[string]any, mapping map[string]string) []inventory.Record {
	recs := make([]inventory.Record, 0, len(items))
	for _, item := range items {
		flat := make(map[string]string, len(item))
		for k, v := range item {
			flat[k] = stringify(v)
		}
		recs = append(recs, mapRecord(flat, mapping))
	}
	return recs
}
