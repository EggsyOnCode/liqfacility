package http

import (
	"io"
	"log/slog"
	nethttp "net/http"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// API of the HTTP adapter, declared by the L10-api test author (D-L10-01).
//
// Routes (JSON; every request needs the X-API-Key header except GET /healthz;
// every POST needs Idempotency-Key and Content-Type: application/json):
//
//	POST /v1/providers                          provider key    201 {providerId}
//	POST /v1/commitments                        provider key    201 {commitmentId}
//	POST /v1/commitments/{id}/cancel            provider key    204
//	GET  /v1/capacity/curve?symbol&chain&address[&at]  any key  200 curve
//	POST /v1/liquidations                       venue key       201 {requestId}
//	POST /v1/liquidations/{id}/cure             venue key       204
//	POST /v1/liquidations/{id}/cancel           venue key       204
//	GET  /v1/liquidations/{id}                  venue key       200 request view
//	GET  /v1/liquidations?positionId=           venue key       200 {requests:[view]}
//	POST /v1/auctions/bids                      provider key    201 {bidId}
//	GET  /v1/auctions/indicative?symbol&chain&address  any key  200 indicative view
//	POST /v1/escrow/{providerId}/deposits       provider key    204
//	POST /v1/escrow/{providerId}/withdrawals    provider key    204
//	GET  /v1/escrow/{providerId}/balance        provider key    200 balance view
//	GET  /v1/reconciliation                     provider key    200 report (own breaks)
//	GET  /healthz                               none            200

// Services are the driving ports the API calls; nothing else (hexagonal rule).
type Services struct {
	Capacity    app.CapacityService
	Liquidation app.LiquidationService
	Auction     app.AuctionService
	Escrow      app.EscrowService
}

// Options configures a Server. Services, Now and MaxWindow are required.
type Options struct {
	Services Services
	// Auth holds the hashed API keys (NFR-07, D-43).
	Auth config.Auth
	// Now supplies the default instant of the capacity curve query.
	Now func() time.Time
	// MaxWindow is the maximum capacity window length given to shared.NewCapacityWindow.
	MaxWindow time.Duration
	// MaxBodyBytes bounds a request body; 0 means 65536 (NFR-08).
	MaxBodyBytes int64
	// Logger receives one JSON line per request with request_id and aggregate_id.
	Logger *slog.Logger
	// Metrics records HTTP latency (and is served by Metrics.Handler); optional.
	Metrics *Metrics
	// TraceWriter, when non-nil, enables OpenTelemetry traces exported to it by
	// the stdout exporter, synchronously (spans are written by the time the
	// response has been written).
	TraceWriter io.Writer
}

// Server is the HTTP API handler.
type Server struct{}

// New validates the options (every API key hash must be 64 lower-case hex
// characters, kinds must be provider or venue, principals non-empty, Now and
// MaxWindow set) and builds the handler. Failures wrap shared.ErrInvalidValue.
func New(opts Options) (*Server, error) { panic("unimplemented") }

// ServeHTTP implements net/http.Handler.
func (s *Server) ServeHTTP(w nethttp.ResponseWriter, r *nethttp.Request) { panic("unimplemented") }

// StatusFor maps a domain error to its HTTP status and stable error code (FR-API-01):
// ErrMarketOpen 409 market_open, ErrWindowBinding 409 window_binding,
// ErrInsufficientEscrow 422 insufficient_escrow, ErrNotFound 404 not_found,
// ErrConflict 409 conflict, ErrInvalidTransition 409 invalid_transition,
// ErrStalePrice 503 stale_price, ErrInvalidValue 400 invalid_request,
// anything else 500 internal. Wrapped errors are matched with errors.Is.
func StatusFor(err error) (status int, code string) { panic("unimplemented") }

var _ = shared.ErrNotFound
