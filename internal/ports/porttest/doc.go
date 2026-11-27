// Package porttest holds the shared contract suites of the driven ports (SRS 9.2:
// one test suite per port, run against every adapter). An adapter's own _test.go
// calls the matching Run...Suite function with a factory for a fresh adapter.
//
// The files of this package are test code owned by the test author: implementers
// make adapters pass the suites, they do not edit them (scripts/gates/test_integrity.sh
// treats this directory like a _test.go file, D-L8-08). The behaviours the
// interfaces leave open are fixed in docs/decisions.md under D-L8-xx.
package porttest
