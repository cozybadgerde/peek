package source

import (
	"context"
	"fmt"
	"sync"

	"github.com/cozybadgerde/peek/internal/inventory"
)

// Collect fetches every provider and merges the results into one inventory.
// It is best effort: a provider whose Fetch fails is skipped and its error is
// returned, while every other provider's records still land in the inventory.
//
// Fetches run concurrently (a provider may be a slow network call), so the
// caller can bound them with a deadline on ctx; the merge afterwards is
// sequential because Inventory is not concurrency-safe. A plain WaitGroup, not
// errgroup, is deliberate: best effort means one source's failure must never
// cancel the others, and every error is surfaced rather than just the first.
// Merging in provider order keeps the result deterministic.
func Collect(ctx context.Context, providers []Provider) (*inventory.Inventory, []error) {
	type result struct {
		recs []inventory.Record
		err  error
	}
	results := make([]result, len(providers))

	var wg sync.WaitGroup
	for i, p := range providers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			recs, err := p.Fetch(ctx)
			results[i] = result{recs: recs, err: err}
		}()
	}
	wg.Wait()

	inv := inventory.New()
	var errs []error
	for i, p := range providers {
		if results[i].err != nil {
			errs = append(errs, fmt.Errorf("source %s: %w", p.Name(), results[i].err))
			continue
		}
		for _, r := range results[i].recs {
			inv.Add(r, p.Name(), p.Priority())
		}
	}
	return inv, errs
}
