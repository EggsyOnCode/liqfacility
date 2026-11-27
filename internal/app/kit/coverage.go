package kit

import "github.com/EggsyOnCode/liqfacility/internal/domain/shared"

// Reasons of a skipped coverage publication (FR-COV-06, FR-COV-12).
const (
	// CoverageSkipStalePrice: the reference price is stale by the D-16 rule.
	CoverageSkipStalePrice = "stale_price"
	// CoverageSkipPositionRead: a position read failed.
	CoverageSkipPositionRead = "position_read"
)

// CoverageObserver receives the coverage outcomes for metrics (FR-COV-12). It is optional: Deps.CoverageObserver
// may be nil.
type CoverageObserver interface {
	// CoveragePublished reports the last published value of the asset.
	CoveragePublished(asset shared.AssetID, coverageBP int64)
	// CoverageSkipped counts a publication that was skipped, with one of the CoverageSkip reasons.
	CoverageSkipped(asset shared.AssetID, reason string)
}
