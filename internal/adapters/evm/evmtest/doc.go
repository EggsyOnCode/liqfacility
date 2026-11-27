// Package evmtest is the Anvil test harness of the evm adapters (milestone M8): it starts a local Anvil on a free
// port, deploys the facility contracts from the forge build artifacts and gives the tests typed access to the chain.
//
// It is test support owned by the test author (precedent: internal/ports/porttest, D-L8-08): the implementer makes
// the adapters pass the tests that use it and does not edit it (PROVISIONAL D-L13-01). Anvil is a hard requirement of
// the suite: when the binary is missing Main exits non-zero with a clear message, it never skips.
package evmtest
