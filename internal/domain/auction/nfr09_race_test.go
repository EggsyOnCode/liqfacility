//go:build race

package auction

// nfr09Slowdown scales the NFR-09 bound: the race detector makes code several times slower
// (measured ~6x for Clear), so the 50 ms SLA is asserted unscaled only in non-race builds.
const nfr09Slowdown = 8
