package ports

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// IDGenerator issues unique opaque identifiers (event IDs, request IDs, fill
// IDs, ...). The simulation adapter is deterministic so runs are reproducible
// (NFR-02, FR-BT-04).
type IDGenerator interface {
	// New returns a fresh unique identifier.
	New() string
}

// SequenceSource issues the global monotonic Sequence numbers of the Liquidation
// context. Values start at 1 and never repeat.
type SequenceSource interface {
	// Next returns the next sequence number.
	Next(ctx context.Context) (shared.Sequence, error)
}
