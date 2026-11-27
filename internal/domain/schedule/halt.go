package schedule

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Halt is a trading halt of one asset (FR-MKT-03, D-09). From Start until
// Resumption the asset's phase is Closed, overriding the session schedule: the
// halt is the half-open interval [Start, Resumption). Resumption inside a
// session raises a reopening event; resumption outside a session raises none.
type Halt struct {
	// Asset is the halted asset.
	Asset shared.AssetID
	// Start is the UTC instant the halt began.
	Start time.Time
	// Resumption is the UTC instant trading resumes or is announced to resume;
	// the zero time while no resumption is known. A halt with a known future
	// Resumption is still in force (ActiveHalts) until that instant passes; the
	// scheduler treats the resumption as having happened only once it is at or
	// before the tick instant (D-51).
	Resumption time.Time
}
