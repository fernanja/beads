//go:build cgo

package beads_test

import (
	"github.com/steveyegge/beads"
	"github.com/steveyegge/beads/internal/storage/embeddeddolt"
)

// Compile-time proof that the embedded Dolt store also satisfies the narrow
// public BlockedQuerier interface (the server Dolt store is asserted in
// blocked_querier_test.go). Trimmed from the query_interfaces_cgo assertions
// of gastownhall PR #4926 (34b9a132f) for the v1.2.2-line backport.
var _ beads.BlockedQuerier = (*embeddeddolt.EmbeddedDoltStore)(nil)
