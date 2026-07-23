package source

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cozybadgerde/peek/internal/inventory"
)

var errFetch = errors.New("fetch failed")

type fakeProvider struct {
	name     string
	priority int
	recs     []inventory.Record
	err      error
}

func (f fakeProvider) Name() string  { return f.name }
func (f fakeProvider) Priority() int { return f.priority }
func (f fakeProvider) Fetch(context.Context) ([]inventory.Record, error) {
	return f.recs, f.err
}

func TestCollectMergesEveryProvider(t *testing.T) {
	a := fakeProvider{name: "a", priority: 1, recs: []inventory.Record{{Fields: map[string]string{"host": "web01"}}}}
	b := fakeProvider{name: "b", priority: 2, recs: []inventory.Record{{Fields: map[string]string{"host": "db01"}}}}

	inv, errs := Collect(context.Background(), []Provider{a, b})

	if len(errs) != 0 {
		t.Fatalf("errs = %v, want none", errs)
	}
	if got := inv.Len(); got != 2 {
		t.Errorf("inventory len = %d, want 2", got)
	}
}

func TestCollectSkipsFailingProviderButKeepsOthers(t *testing.T) {
	good := fakeProvider{name: "good", priority: 1, recs: []inventory.Record{{Fields: map[string]string{"host": "web01"}}}}
	bad := fakeProvider{name: "bad", priority: 1, err: errFetch}

	inv, errs := Collect(context.Background(), []Provider{bad, good})

	if got := inv.Len(); got != 1 {
		t.Errorf("inventory len = %d, want 1 (good provider survives)", got)
	}
	if len(errs) != 1 {
		t.Fatalf("errs = %v, want exactly 1", errs)
	}
	if !errors.Is(errs[0], errFetch) {
		t.Errorf("err = %v, want it to wrap errFetch", errs[0])
	}
	if got := errs[0].Error(); !strings.Contains(got, "source bad") {
		t.Errorf("err = %q, want it to name the failing source", got)
	}
}

func TestCollectSurfacesEveryFailureAndStillMerges(t *testing.T) {
	// Best effort: two sources fail, but both errors are surfaced (not just the
	// first) and the healthy source still lands. Errors keep provider order.
	bad1 := fakeProvider{name: "bad1", err: errFetch}
	good := fakeProvider{name: "good", priority: 1, recs: []inventory.Record{{Fields: map[string]string{"host": "web01"}}}}
	bad2 := fakeProvider{name: "bad2", err: errFetch}

	inv, errs := Collect(context.Background(), []Provider{bad1, good, bad2})

	if got := inv.Len(); got != 1 {
		t.Errorf("inventory len = %d, want 1 (healthy source survives)", got)
	}
	if len(errs) != 2 {
		t.Fatalf("errs = %v, want exactly 2", errs)
	}
	if !strings.Contains(errs[0].Error(), "source bad1") || !strings.Contains(errs[1].Error(), "source bad2") {
		t.Errorf("errors = %v, want them in provider order (bad1 then bad2)", errs)
	}
}

func TestCollectEmpty(t *testing.T) {
	inv, errs := Collect(context.Background(), nil)

	if len(errs) != 0 {
		t.Errorf("errs = %v, want none", errs)
	}
	if got := inv.Len(); got != 0 {
		t.Errorf("inventory len = %d, want 0", got)
	}
}
