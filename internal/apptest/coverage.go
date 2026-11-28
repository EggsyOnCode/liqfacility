package apptest

import (
	"context"
	"sync"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/simvenue"
	"github.com/EggsyOnCode/liqfacility/internal/app/facility"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// CoveragePublication is one PublishCoverage call the rig's venue received.
type CoveragePublication struct {
	Asset      shared.AssetID
	BP         int64
	ValidUntil time.Time
	// At is the clock's instant of the call.
	At time.Time
}

// CoverageVenue decorates the simulated venue for the coverage tests (stage 6): it records every
// PublishCoverage call (the simulated venue's own PublishCoverage belongs to lane LC4) and can fail
// Positions or PublishCoverage on demand.
type CoverageVenue struct {
	*simvenue.Venue
	clock ports.Clock

	mu            sync.Mutex
	pubs          []CoveragePublication
	failPositions error
	failPublish   error
	positionReads int
}

// NewCoverageVenue wraps v.
func NewCoverageVenue(v *simvenue.Venue, clock ports.Clock) *CoverageVenue {
	return &CoverageVenue{Venue: v, clock: clock}
}

// FailPositions makes every Positions call return err until it is called with nil.
func (v *CoverageVenue) FailPositions(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.failPositions = err
}

// FailPublish makes every PublishCoverage call return err (and record nothing) until it is called with nil.
func (v *CoverageVenue) FailPublish(err error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.failPublish = err
}

// Publications returns the recorded PublishCoverage calls in order.
func (v *CoverageVenue) Publications() []CoveragePublication {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]CoveragePublication(nil), v.pubs...)
}

// PositionReads is the number of Positions calls so far.
func (v *CoverageVenue) PositionReads() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.positionReads
}

// PublishCoverage implements ports.VenueGateway.
func (v *CoverageVenue) PublishCoverage(_ context.Context, asset shared.AssetID, bp int64, until time.Time) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.failPublish != nil {
		return v.failPublish
	}
	v.pubs = append(v.pubs, CoveragePublication{Asset: asset, BP: bp, ValidUntil: until, At: v.clock.Now()})
	return nil
}

// Positions implements ports.VenueGateway.
func (v *CoverageVenue) Positions(ctx context.Context, venue shared.VenueID, asset shared.AssetID) ([]ports.PositionView, error) {
	v.mu.Lock()
	v.positionReads++
	err := v.failPositions
	v.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return v.Venue.Positions(ctx, venue, asset)
}

// CoverageSkip is one skipped publication seen by a CoverageRecorder.
type CoverageSkip struct {
	Asset  shared.AssetID
	Reason string
}

// CoverageRecorder is a kit.CoverageObserver that remembers what it was told.
type CoverageRecorder struct {
	mu        sync.Mutex
	published []CoveragePublication
	skips     []CoverageSkip
}

// CoveragePublished implements kit.CoverageObserver.
func (o *CoverageRecorder) CoveragePublished(asset shared.AssetID, bp int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.published = append(o.published, CoveragePublication{Asset: asset, BP: bp})
}

// CoverageSkipped implements kit.CoverageObserver.
func (o *CoverageRecorder) CoverageSkipped(asset shared.AssetID, reason string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.skips = append(o.skips, CoverageSkip{Asset: asset, Reason: reason})
}

// Published returns the reported values in order.
func (o *CoverageRecorder) Published() []CoveragePublication {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]CoveragePublication(nil), o.published...)
}

// Skips returns the reported skips in order.
func (o *CoverageRecorder) Skips() []CoverageSkip {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]CoverageSkip(nil), o.skips...)
}

// WithCoverageVenue installs a CoverageVenue and a CoverageRecorder (Rig.Cov, Rig.Obs) as the rig's venue
// gateway and coverage observer.
func WithCoverageVenue() Option {
	return func(r *Rig) {
		r.Cov = NewCoverageVenue(r.Venue, r.Clock)
		r.Obs = &CoverageRecorder{}
	}
}

// CoverageConfig is the standard coverage configuration of the stage 6 tests: stress drop 1500 bp, publish
// interval 15m, margin 30m, venues venue-1 and venue-2 with a 1000 bp discount cap each, buffer 500 bp.
func CoverageConfig(c *facility.Config) {
	c.CoverageStressDropBP = 1500
	c.CoveragePublishInterval = 15 * time.Minute
	c.CoverageValidUntilMargin = 30 * time.Minute
	c.CoverageVenues = []shared.VenueID{Venue1, Venue2}
	c.DiscountCapBPByMarket = map[string]int{Venue1: 1000, Venue2: 1000}
	c.TargetBufferBP = 500
}
