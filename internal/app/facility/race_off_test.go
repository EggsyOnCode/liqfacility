//go:build !race

package facility_test

// raceSlowdown scales the NFR-09 latency bound under the race detector; the
// plain build asserts the SRS bound itself.
const raceSlowdown = 1
