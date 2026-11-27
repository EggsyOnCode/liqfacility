// Package liquidation implements the Liquidation use cases of the application
// layer (SRS 7.1, FR-LIQ-01..15): submission with immediate reservation, cure
// and cancel, the fill decision with its fill-time health check, tick-driven
// settlement retries, draining of the queue when capacity appears, the
// return-to-venue rule, the reaction to a cleared auction, venue notifications
// and queue marks. A use case that touches several aggregates does so in one
// UnitOfWork transaction; effects on money and on the venue happen after commit.
package liquidation

import (
	"errors"
	"sync"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Service implements app.LiquidationService and app.SettlementDriver, and the
// Liquidation context's event handlers.
type Service struct {
	env *kit.Env

	mu   sync.Mutex
	last map[shared.RequestID]shared.RequestState // last state reported to the venue, for the From of the next report
}

var (
	_ app.LiquidationService = (*Service)(nil)
	_ app.SettlementDriver   = (*Service)(nil)
)

// New builds the service over the shared environment.
func New(env *kit.Env) *Service {
	return &Service{env: env, last: map[shared.RequestID]shared.RequestState{}}
}

// ignoreNotFound turns an error wrapping shared.ErrNotFound into nil.
func ignoreNotFound(err error) error {
	if errors.Is(err, shared.ErrNotFound) {
		return nil
	}
	return err
}
