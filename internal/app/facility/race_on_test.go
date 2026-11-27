//go:build race

package facility_test

// raceSlowdown scales the NFR-09 latency bound under the race detector, which
// slows execution by an order of magnitude; the plain build asserts the SRS bound.
const raceSlowdown = 10
