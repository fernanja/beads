package beads_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/steveyegge/beads"
	"github.com/steveyegge/beads/internal/storage"
	"github.com/steveyegge/beads/internal/storage/dolt"
)

// Compile-time proof that the concrete server Dolt store satisfies the narrow
// public BlockedQuerier interface, pinning it to a real implementation and
// complementing the engine-interface guard in beads.go. (The embedded Dolt
// store is asserted in blocked_querier_cgo_test.go.)
//
// Trimmed from the query_interfaces tests of gastownhall PR #4926 (34b9a132f)
// for the v1.2.2-line backport, which carries only the BlockedQuerier surface.
var _ beads.BlockedQuerier = (*dolt.DoltStore)(nil)

// TestBlockedQuerierAgainstRealDolt exercises AsBlockedQuerier and
// IsBlockedBatch against a live Dolt Storage through the public surface — the
// runtime complement to the compile-time guards — and locks batch/per-row
// parity in on the public API.
func TestBlockedQuerierAgainstRealDolt(t *testing.T) {
	skipIfNoDoltServer(t)

	ctx := context.Background()
	store, err := beads.Open(ctx, filepath.Join(t.TempDir(), "bq-dolt"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()
	if err := store.SetConfig(ctx, "issue_prefix", "qi"); err != nil {
		t.Fatalf("SetConfig: %v", err)
	}

	mk := func(id string) {
		iss := &beads.Issue{ID: id, Title: id, Status: beads.StatusOpen, Priority: 2, IssueType: beads.TypeTask}
		if err := store.CreateIssue(ctx, iss, "tester"); err != nil {
			t.Fatalf("CreateIssue %s: %v", id, err)
		}
	}
	mk("qi-target")
	mk("qi-src")
	if err := store.AddDependency(ctx, &beads.Dependency{IssueID: "qi-src", DependsOnID: "qi-target", Type: beads.DepBlocks}, "tester"); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}

	bq, ok := beads.AsBlockedQuerier(store)
	if !ok {
		t.Fatalf("AsBlockedQuerier returned ok=false for a live Dolt Storage")
	}
	batch, err := bq.IsBlockedBatch(ctx, []string{"qi-src", "qi-target"})
	if err != nil {
		t.Fatalf("IsBlockedBatch: %v", err)
	}
	// qi-src blocks-depends on the open qi-target, so it is blocked; qi-target
	// has no open blocker. The batch value must match per-row IsBlocked.
	for _, id := range []string{"qi-src", "qi-target"} {
		want, _, err := bq.IsBlocked(ctx, id)
		if err != nil {
			t.Fatalf("IsBlocked(%s): %v", id, err)
		}
		if batch[id] != want {
			t.Fatalf("IsBlockedBatch[%s] = %v, want %v (per-row IsBlocked)", id, batch[id], want)
		}
	}
	if !batch["qi-src"] {
		t.Fatalf("IsBlockedBatch[qi-src] = false, want true (blocked by open qi-target)")
	}
}

// TestAsBlockedQuerierResolvesThroughHookDecorator proves the decorator
// contract that lets AsBlockedQuerier use a single direct assertion (no
// UnwrapStore): a HookFiringStore embeds storage.DoltStorage, so the narrow
// surface promotes through it and resolves without unwrapping.
func TestAsBlockedQuerierResolvesThroughHookDecorator(t *testing.T) {
	skipIfNoDoltServer(t)

	ctx := context.Background()
	store, err := beads.Open(ctx, filepath.Join(t.TempDir(), "bq-deco-dolt"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	ds, ok := store.(storage.DoltStorage)
	if !ok {
		t.Fatalf("live Dolt store is not a storage.DoltStorage")
	}
	// nil runner => passthrough decorator; the narrow surface is promoted from
	// the embedded engine interface, not overridden.
	decorated := storage.NewHookFiringStore(ds, nil)

	if _, ok := beads.AsBlockedQuerier(decorated); !ok {
		t.Errorf("AsBlockedQuerier returned ok=false through a HookFiringStore decorator")
	}
}
