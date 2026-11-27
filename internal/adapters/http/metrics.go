package http

import (
	nethttp "net/http"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Metrics is the Prometheus registry of the facility (NFR-10), private to one
// instance (not the global registry) so tests are isolated.
//
// Series (label asset is shared.AssetID.String()):
//
//	liq_queue_depth{asset}                gauge
//	liq_available_capacity{asset}         gauge, quantity as a float
//	liq_fills_total{asset}                counter
//	liq_auction_volume{asset}             counter, quantity as a float
//	liq_reservation_expiries_total{asset} counter
//	liq_http_request_duration_seconds     histogram, labels method, route, status;
//	                                      route is the pattern ("/v1/liquidations/{id}"),
//	                                      never the raw path.
type Metrics struct{}

// NewMetrics builds an empty registry.
func NewMetrics() *Metrics { panic("unimplemented") }

// Handler serves the Prometheus text exposition format.
func (m *Metrics) Handler() nethttp.Handler { panic("unimplemented") }

// SetQueueDepth sets the queue depth of the asset.
func (m *Metrics) SetQueueDepth(asset shared.AssetID, depth int) { panic("unimplemented") }

// SetAvailableCapacity sets the available capacity of the asset.
func (m *Metrics) SetAvailableCapacity(asset shared.AssetID, q shared.Quantity) {
	panic("unimplemented")
}

// AddFills adds n fills.
func (m *Metrics) AddFills(asset shared.AssetID, n int) { panic("unimplemented") }

// AddAuctionVolume adds cleared auction volume.
func (m *Metrics) AddAuctionVolume(asset shared.AssetID, q shared.Quantity) { panic("unimplemented") }

// AddReservationExpiries adds n reservation expiries.
func (m *Metrics) AddReservationExpiries(asset shared.AssetID, n int) { panic("unimplemented") }
