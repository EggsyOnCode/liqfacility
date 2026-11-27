package http

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	nethttp "net/http"
	"regexp"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/systemclock"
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

const defaultMaxBody = 65536

var (
	idempotencyKeyRE = regexp.MustCompile(`^[A-Za-z0-9._:~-]{1,128}$`)
	requestIDRE      = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// Server is the HTTP API handler.
type Server struct {
	svc       Services
	auth      *authenticator
	now       func() time.Time
	maxWindow time.Duration
	maxBody   int64
	log       *slog.Logger
	metrics   *Metrics
	trace     *tracing
	idem      *idempotencyCache
	routes    *router
	clock     func() time.Time // request timing only; never domain time
}

// New validates the options (every API key hash must be 64 lower-case hex
// characters, kinds must be provider or venue, principals non-empty, Now and
// MaxWindow set) and builds the handler. Failures wrap shared.ErrInvalidValue.
func New(opts Options) (*Server, error) {
	if err := validateOptions(opts); err != nil {
		return nil, err
	}
	auth, err := newAuthenticator(opts.Auth)
	if err != nil {
		return nil, err
	}
	s := &Server{
		svc: opts.Services, auth: auth, now: opts.Now, maxWindow: opts.MaxWindow, maxBody: opts.MaxBodyBytes,
		log: opts.Logger, metrics: opts.Metrics, idem: newIdempotencyCache(), clock: systemclock.New().Now,
	}
	if s.maxBody <= 0 {
		s.maxBody = defaultMaxBody
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	if opts.TraceWriter != nil {
		if s.trace, err = newTracing(opts.TraceWriter); err != nil {
			return nil, fmt.Errorf("%w: tracing: %v", shared.ErrInvalidValue, err)
		}
	}
	s.routes = s.buildRoutes()
	return s, nil
}

func validateOptions(o Options) error {
	sv := o.Services
	if sv.Capacity == nil || sv.Liquidation == nil || sv.Auction == nil || sv.Escrow == nil {
		return fmt.Errorf("%w: all four services are required", shared.ErrInvalidValue)
	}
	if o.Now == nil {
		return fmt.Errorf("%w: Now is required", shared.ErrInvalidValue)
	}
	if o.MaxWindow <= 0 {
		return fmt.Errorf("%w: MaxWindow must be positive", shared.ErrInvalidValue)
	}
	return nil
}

// Shutdown flushes and stops tracing.
func (s *Server) Shutdown(ctx context.Context) error { return s.trace.shutdown(ctx) }

// call is one authenticated request on its way to a handler.
type call struct {
	r      *nethttp.Request
	ctx    context.Context
	who    principal
	params map[string]string
	body   any
	key    string // the Idempotency-Key header, validated
	rc     *reqState
}

// pathID returns a validated path parameter.
func (c *call) pathID(name string) (string, error) {
	v := c.params[name]
	if !validText(v, true) {
		return "", badRequest("invalid path parameter: " + name)
	}
	c.rc.aggregate = v
	return v, nil
}

// cmdKey namespaces the header value by the principal (and the resource it
// names), so no caller can replay another's command (NFR-07, D-L10-03).
func (c *call) cmdKey(scope ...string) string {
	k := c.who.id
	for _, s := range scope {
		k += ":" + s
	}
	return k + ":" + c.key
}

// ServeHTTP implements net/http.Handler.
func (s *Server) ServeHTTP(w nethttp.ResponseWriter, r *nethttp.Request) {
	rc := &reqState{id: requestID(r)}
	w.Header().Set("X-Request-Id", rc.id)
	rt, params, allow := s.routes.match(r.Method, r.URL.Path)
	label := unmatchedRoute
	if rt != nil {
		label = rt.pattern
	}
	ctx, span := s.trace.start(r.Context(), r.Method, label, rc.id)
	sw := &statusWriter{ResponseWriter: w}
	start := s.clock()
	defer func() {
		if p := recover(); p != nil {
			s.recovered(sw, rc, p)
		}
		s.finish(sw, rc, r.Method, label, s.clock().Sub(start), span)
	}()
	s.dispatch(sw, r.WithContext(ctx), rc, rt, params, allow)
}

func (s *Server) dispatch(w nethttp.ResponseWriter, r *nethttp.Request, rc *reqState, rt *route, params map[string]string, allow []string) {
	if rt != nil && rt.role == roleNone {
		s.runRead(w, rt, &call{r: r, ctx: r.Context(), rc: rc})
		return
	}
	who, ok := s.auth.lookup(r.Header.Get("X-API-Key"))
	if !ok {
		w.Header().Set("WWW-Authenticate", `ApiKey realm="liqfacility"`)
		s.writeError(w, rc, unauthorized())
		return
	}
	if rt == nil {
		s.notFoundOrWrongMethod(w, rc, allow)
		return
	}
	if !who.permits(rt.role) {
		s.writeError(w, rc, forbidden())
		return
	}
	c := &call{r: r, ctx: r.Context(), who: who, params: params, rc: rc}
	if rt.mutating {
		s.runMutating(w, rt, c)
		return
	}
	s.runRead(w, rt, c)
}

func (s *Server) notFoundOrWrongMethod(w nethttp.ResponseWriter, rc *reqState, allow []string) {
	if len(allow) == 0 {
		s.writeError(w, rc, &apiError{nethttp.StatusNotFound, "not_found", "no such route"})
		return
	}
	for i, m := range allow {
		if i == 0 {
			w.Header().Set("Allow", m)
		} else {
			w.Header().Add("Allow", m)
		}
	}
	s.writeError(w, rc, &apiError{nethttp.StatusMethodNotAllowed, "method_not_allowed", "method not allowed"})
}

func (s *Server) runRead(w nethttp.ResponseWriter, rt *route, c *call) {
	out, err := rt.h(c)
	if err != nil {
		s.writeError(w, c.rc, err)
		return
	}
	s.writeOutcome(w, c.rc, out)
}

func (s *Server) runMutating(w nethttp.ResponseWriter, rt *route, c *call) {
	if err := s.readMutation(rt, c); err != nil {
		s.writeError(w, c.rc, err)
		return
	}
	slot := fmt.Sprintf("%s\x00%s\x00%s %s\x00%s", c.who.kind, c.who.id, c.r.Method, c.r.URL.Path, c.key)
	fp := sha256.Sum256(canonical(c.body))
	entry, owner, err := s.idem.begin(c.ctx, slot, fp)
	if err != nil {
		s.writeError(w, c.rc, err)
		return
	}
	if !owner {
		c.rc.aggregate = entry.resp.aggregate
		s.writeStored(w, entry.resp)
		return
	}
	var resp stored
	keep := false
	defer func() { s.idem.finish(slot, entry, resp, keep) }()
	out, err := rt.h(c)
	if err != nil {
		s.writeError(w, c.rc, err)
		return
	}
	resp, keep = s.render(out), true
	c.rc.aggregate = out.aggregate
	s.writeStored(w, resp)
}

// readMutation checks the Idempotency-Key, then reads, frames and strictly
// parses the body (FR-API-03, NFR-08).
func (s *Server) readMutation(rt *route, c *call) error {
	c.key = c.r.Header.Get("Idempotency-Key")
	if c.key == "" {
		return &apiError{nethttp.StatusBadRequest, "idempotency_key_required", "the Idempotency-Key header is required"}
	}
	if !idempotencyKeyRE.MatchString(c.key) {
		return badRequest("malformed Idempotency-Key")
	}
	raw, err := io.ReadAll(io.LimitReader(c.r.Body, s.maxBody+1))
	if err != nil {
		return badRequest("unreadable body")
	}
	if int64(len(raw)) > s.maxBody {
		return &apiError{nethttp.StatusRequestEntityTooLarge, "payload_too_large", "request body too large"}
	}
	if len(raw) == 0 {
		if rt.emptyIsObj {
			c.body = map[string]any{}
		}
		return nil
	}
	if mt, _, err := mime.ParseMediaType(c.r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		return &apiError{nethttp.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json"}
	}
	if c.body, err = parseStrict(raw); err != nil {
		return badRequest("malformed JSON")
	}
	return nil
}

func (s *Server) render(o outcome) stored {
	st := stored{status: o.status, aggregate: o.aggregate}
	if o.body != nil {
		b, err := json.Marshal(o.body)
		if err != nil {
			return stored{status: nethttp.StatusInternalServerError, body: []byte(`{"error":{"code":"internal","message":"internal error"}}`)}
		}
		st.body = b
	}
	return st
}

func (s *Server) writeOutcome(w nethttp.ResponseWriter, rc *reqState, o outcome) {
	if o.aggregate != "" {
		rc.aggregate = o.aggregate
	}
	s.writeStored(w, s.render(o))
}

func (s *Server) writeStored(w nethttp.ResponseWriter, st stored) {
	if len(st.body) > 0 {
		w.Header().Set("Content-Type", "application/json")
	}
	w.WriteHeader(st.status)
	_, _ = w.Write(st.body)
}

func (s *Server) writeError(w nethttp.ResponseWriter, rc *reqState, err error) {
	status, code := StatusFor(err)
	rc.errCode = code
	b, merr := json.Marshal(errorJSON{Error: errorBody{Code: code, Message: messageFor(err)}, RequestID: rc.id})
	if merr != nil {
		b = []byte(`{"error":{"code":"internal","message":"internal error"}}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
