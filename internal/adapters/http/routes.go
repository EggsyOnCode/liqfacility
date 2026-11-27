package http

import (
	nethttp "net/http"
	"strings"
)

// unmatchedRoute labels requests that match no route, so unknown paths cannot
// explode metric label cardinality (NFR-10).
const unmatchedRoute = "unmatched"

// route is one entry of the route table; the pattern is also the metric label.
type route struct {
	method     string
	pattern    string
	segs       []string
	role       role
	mutating   bool
	emptyIsObj bool // an empty body means {} (cure)
	h          handler
}

func newRoute(method, pattern string, r role, h handler) *route {
	return &route{method: method, pattern: pattern, segs: split(pattern), role: r, mutating: method == nethttp.MethodPost, h: h}
}

func split(path string) []string { return strings.Split(strings.Trim(path, "/"), "/") }

// matchPath returns the captured path parameters when the path fits the route.
func (rt *route) matchPath(segs []string) (map[string]string, bool) {
	if len(segs) != len(rt.segs) {
		return nil, false
	}
	var params map[string]string
	for i, want := range rt.segs {
		if strings.HasPrefix(want, "{") {
			if params == nil {
				params = map[string]string{}
			}
			params[strings.Trim(want, "{}")] = segs[i]
			continue
		}
		if want != segs[i] {
			return nil, false
		}
	}
	return params, true
}

// router finds the route of a request; when only the method is wrong it
// reports the methods that would match (405 with Allow).
type router struct{ routes []*route }

func (r *router) match(method, path string) (rt *route, params map[string]string, allow []string) {
	segs := split(path)
	for _, c := range r.routes {
		p, ok := c.matchPath(segs)
		if !ok {
			continue
		}
		if c.method == method {
			return c, p, nil
		}
		allow = append(allow, c.method)
	}
	return nil, nil, allow
}

func (s *Server) buildRoutes() *router {
	post := func(p string, r role, h handler) *route { return newRoute(nethttp.MethodPost, p, r, h) }
	get := func(p string, r role, h handler) *route { return newRoute(nethttp.MethodGet, p, r, h) }
	cure := post("/v1/liquidations/{id}/cure", roleVenue, s.cure)
	cure.emptyIsObj = true
	return &router{routes: []*route{
		get("/healthz", roleNone, s.healthz),
		post("/v1/providers", roleProvider, s.registerProvider),
		post("/v1/commitments", roleProvider, s.postCommitment),
		post("/v1/commitments/{id}/cancel", roleProvider, s.cancelCommitment),
		get("/v1/capacity/curve", roleAny, s.capacityCurve),
		post("/v1/liquidations", roleVenue, s.submit),
		get("/v1/liquidations", roleVenue, s.findByPosition),
		cure,
		post("/v1/liquidations/{id}/cancel", roleVenue, s.cancelLiquidation),
		get("/v1/liquidations/{id}", roleVenue, s.status),
		post("/v1/auctions/bids", roleProvider, s.placeBid),
		get("/v1/auctions/indicative", roleAny, s.indicative),
		post("/v1/escrow/{providerId}/deposits", roleProvider, s.deposit),
		post("/v1/escrow/{providerId}/withdrawals", roleProvider, s.withdraw),
		get("/v1/escrow/{providerId}/balance", roleProvider, s.balance),
		get("/v1/reconciliation", roleProvider, s.reconciliation),
	}}
}
