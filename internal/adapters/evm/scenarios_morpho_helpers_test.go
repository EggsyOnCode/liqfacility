package evm_test

import (
	"github.com/EggsyOnCode/liqfacility/internal/ports"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

// runScenario runs a loaded scenario, in memory when nb is nil, on the backend nb builds otherwise.
func runScenario(sc *scenario.Scenario, root string, nb func(clock ports.Clock) (*scenario.Backend, error)) (*scenario.Report, error) {
	return scenario.Run(ctx, sc, scenario.Options{Root: root, NewBackend: nb})
}
