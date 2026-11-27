package http

import (
	nethttp "net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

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
//	liqfacility_coverage_bp{asset}        gauge, the last published coverage (FR-COV-12)
//	liqfacility_coverage_skipped_total{asset,reason} counter, reason stale_price or position_read
//	liq_http_request_duration_seconds     histogram, labels method, route, status;
//	                                      route is the pattern ("/v1/liquidations/{id}"),
//	                                      never the raw path.
type Metrics struct {
	reg         *prometheus.Registry
	queueDepth  *prometheus.GaugeVec
	available   *prometheus.GaugeVec
	fills       *prometheus.CounterVec
	auctionVol  *prometheus.CounterVec
	expiries    *prometheus.CounterVec
	httpLatency *prometheus.HistogramVec
	coverage    *prometheus.GaugeVec
	covSkipped  *prometheus.CounterVec
}

// NewMetrics builds an empty registry.
func NewMetrics() *Metrics {
	asset := []string{"asset"}
	m := &Metrics{
		reg: prometheus.NewRegistry(),
		queueDepth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "liq_queue_depth", Help: "Liquidation requests queued per asset."}, asset),
		available: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "liq_available_capacity", Help: "Available committed capacity per asset."}, asset),
		fills: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "liq_fills_total", Help: "Fills per asset."}, asset),
		auctionVol: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "liq_auction_volume", Help: "Cleared auction volume per asset."}, asset),
		expiries: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "liq_reservation_expiries_total", Help: "Reservation expiries per asset."}, asset),
		httpLatency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "liq_http_request_duration_seconds", Help: "HTTP request latency.",
			Buckets: prometheus.DefBuckets}, []string{"method", "route", "status"}),
		coverage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "liqfacility_coverage_bp", Help: "Last published coverage in basis points per asset."}, asset),
		covSkipped: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "liqfacility_coverage_skipped_total", Help: "Skipped coverage publications per asset and reason."}, []string{"asset", "reason"}),
	}
	m.reg.MustRegister(m.queueDepth, m.available, m.fills, m.auctionVol, m.expiries, m.httpLatency, m.coverage, m.covSkipped)
	// A vector without a child is absent from the exposition; create the health
	// check's series so the histogram is advertised from the first scrape.
	m.httpLatency.WithLabelValues(nethttp.MethodGet, "/healthz", "200")
	return m
}

// Handler serves the Prometheus text exposition format.
func (m *Metrics) Handler() nethttp.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{})
}

// SetQueueDepth sets the queue depth of the asset.
func (m *Metrics) SetQueueDepth(asset shared.AssetID, depth int) {
	m.queueDepth.WithLabelValues(asset.String()).Set(float64(depth))
}

// SetAvailableCapacity sets the available capacity of the asset.
func (m *Metrics) SetAvailableCapacity(asset shared.AssetID, q shared.Quantity) {
	m.available.WithLabelValues(asset.String()).Set(quantityFloat(q))
}

// AddFills adds n fills.
func (m *Metrics) AddFills(asset shared.AssetID, n int) {
	if n > 0 {
		m.fills.WithLabelValues(asset.String()).Add(float64(n))
	}
}

// AddAuctionVolume adds cleared auction volume.
func (m *Metrics) AddAuctionVolume(asset shared.AssetID, q shared.Quantity) {
	m.auctionVol.WithLabelValues(asset.String()).Add(quantityFloat(q))
}

// AddReservationExpiries adds n reservation expiries.
func (m *Metrics) AddReservationExpiries(asset shared.AssetID, n int) {
	if n > 0 {
		m.expiries.WithLabelValues(asset.String()).Add(float64(n))
	}
}

// observeHTTP records one request; a nil Metrics records nothing.
func (m *Metrics) observeHTTP(method, route string, status int, d time.Duration) {
	if m == nil {
		return
	}
	m.httpLatency.WithLabelValues(safeMethod(method), route, strconv.Itoa(status)).Observe(d.Seconds())
}

// CoveragePublished sets liqfacility_coverage_bp{asset} to the last published value (FR-COV-12).
func (m *Metrics) CoveragePublished(asset shared.AssetID, coverageBP int64) {
	m.coverage.WithLabelValues(asset.String()).Set(float64(coverageBP))
}

// CoverageSkipped adds one to liqfacility_coverage_skipped_total{asset,reason} (FR-COV-12).
func (m *Metrics) CoverageSkipped(asset shared.AssetID, reason string) {
	m.covSkipped.WithLabelValues(asset.String(), reason).Inc()
}
