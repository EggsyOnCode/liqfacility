// Package capacity implements the Capacity use cases of the application layer
// (SRS 7.1): provider registration, commitment posting and cancellation, the
// capacity curve, and the scheduler-driven activation and expiry of
// commitments. Money moves only through ports.Settlement, outside any
// transaction (D-22, D-24).
package capacity

import (
	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/app/kit"
)

// Service implements app.CapacityService.
type Service struct {
	env *kit.Env
}

var _ app.CapacityService = (*Service)(nil)

// New builds the service over the shared environment.
func New(env *kit.Env) *Service { return &Service{env: env} }
