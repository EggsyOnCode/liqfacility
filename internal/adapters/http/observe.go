package http

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	nethttp "net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// reqState is what a request learns on its way and the log line reports.
type reqState struct {
	id        string
	aggregate string
	errCode   string
}

// requestID honours a well-formed client X-Request-Id and otherwise makes one.
func requestID(r *nethttp.Request) string {
	if v := r.Header.Get("X-Request-Id"); requestIDRE.MatchString(v) {
		return v
	}
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "req-unavailable"
	}
	return hex.EncodeToString(b[:])
}

// statusWriter remembers the status code written.
type statusWriter struct {
	nethttp.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = nethttp.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// recovered turns a handler panic into a 500 and logs it with the request ID.
func (s *Server) recovered(w *statusWriter, rc *reqState, p any) {
	if p == nethttp.ErrAbortHandler {
		panic(p)
	}
	s.log.Error("panic in handler", "request_id", rc.id, "aggregate_id", rc.aggregate, "panic", fmt.Sprint(p))
	if w.status == 0 {
		s.writeError(w, rc, fmt.Errorf("panic"))
	}
	rc.errCode = "internal"
}

// finish closes the span, records latency and writes the access line.
func (s *Server) finish(w *statusWriter, rc *reqState, method, route string, d time.Duration, span trace.Span) {
	status := w.status
	if status == 0 {
		status = nethttp.StatusOK
	}
	span.SetAttributes(attribute.Int("http.response.status_code", status))
	span.End()
	s.metrics.observeHTTP(method, route, status, d)
	level := slog.LevelInfo
	switch {
	case status >= 500:
		level = slog.LevelError
	case status >= 400:
		level = slog.LevelWarn
	}
	attrs := []any{
		"request_id", rc.id, "aggregate_id", rc.aggregate,
		"method", method, "route", route, "status", status,
		"duration_ms", float64(d.Microseconds()) / 1000,
	}
	if rc.errCode != "" {
		attrs = append(attrs, "error_code", rc.errCode)
	}
	s.log.Log(context.Background(), level, "request", attrs...)
}

// tracing exports one span per request to a writer with the OTel stdout exporter.
type tracing struct {
	tp *sdktrace.TracerProvider
	tr trace.Tracer
}

func newTracing(w io.Writer) (*tracing, error) {
	exp, err := stdouttrace.New(stdouttrace.WithWriter(w))
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp))
	return &tracing{tp: tp, tr: tp.Tracer("liqfacility/http")}, nil
}

// start opens the request span; with tracing disabled it returns a no-op span.
func (t *tracing) start(ctx context.Context, method, route, rid string) (context.Context, trace.Span) {
	if t == nil {
		return ctx, trace.SpanFromContext(ctx)
	}
	return t.tr.Start(ctx, method+" "+route, trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attribute.String("request_id", rid), attribute.String("http.route", route),
			attribute.String("http.request.method", safeMethod(method))))
}

func (t *tracing) shutdown(ctx context.Context) error {
	if t == nil {
		return nil
	}
	return t.tp.Shutdown(ctx)
}

// safeMethod bounds the cardinality of the method label and attribute.
func safeMethod(m string) string {
	switch m {
	case nethttp.MethodGet, nethttp.MethodPost, nethttp.MethodPut, nethttp.MethodPatch,
		nethttp.MethodDelete, nethttp.MethodHead, nethttp.MethodOptions:
		return m
	}
	return "OTHER"
}
