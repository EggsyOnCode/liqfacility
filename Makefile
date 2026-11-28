# Makefile for liqfacility. `make ci` mirrors .github/workflows/ci.yml.
# Go is pinned to 1.24.6 (gvm locally, setup-go in CI); Foundry lives in ~/.foundry/bin; Go tools are
# installed by `make tools` into .tools/bin (versions recorded in tools.md).

# Locally: gvm go1.24.6. Elsewhere (CI uses actions/setup-go 1.24.6): the go on PATH.
# Override with `make GO_ROOT=/path/to/go`.
GVM_GO    := $(HOME)/.gvm/gos/go1.24.6
GO_ROOT   ?= $(if $(wildcard $(GVM_GO)/bin/go),$(GVM_GO),$(shell go env GOROOT 2>/dev/null))
export GOROOT := $(GO_ROOT)
export GOPATH := $(HOME)/go
export GOTOOLCHAIN := local
export GOFLAGS :=
# Lane worktrees share the main checkout's .tools (git common dir).
COMMON_TOOLS := $(abspath $(shell git rev-parse --path-format=absolute --git-common-dir 2>/dev/null)/../.tools/bin)
export PATH := $(CURDIR)/.tools/bin:$(COMMON_TOOLS):$(GO_ROOT)/bin:$(HOME)/.foundry/bin:$(HOME)/.local/bin:$(PATH)

# Use the locally installed solc 0.8.19 (pinned in contracts/foundry.toml) so
# Foundry never downloads a compiler.
ifneq ($(wildcard $(HOME)/.local/bin/solc),)
export FOUNDRY_SOLC := $(HOME)/.local/bin/solc
endif

# Pinned tool versions (see tools.md).
GOLANGCI_LINT_VERSION := v1.64.8
STATICCHECK_VERSION   := 2025.1.1
GREMLINS_VERSION      := v0.5.0
ABIGEN_VERSION        := v1.15.11

.PHONY: bench backtest-determinism gates-selftest trace-full ci fmt-check vet lint staticcheck test cover arch trace nofloat mutation mutation-ci forge-test forge-cover forge-fmt tools bindings

ci: fmt-check vet lint staticcheck test cover arch trace nofloat gates-selftest forge-fmt forge-test

fmt-check:
	@out="$$(gofmt -l cmd internal)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...

lint:
	golangci-lint run ./...

staticcheck:
	staticcheck ./...

test:
	go test -p 4 -race -timeout 30m ./...

cover:
	scripts/gates/coverage.sh

arch:
	go test -race -count=1 -run 'TestNFR_12|TestArch_' ./internal/archtest/...

# STAGE selects the IDs enforced (scripts/gates/stage_ids/<STAGE>.txt); empty enforces the whole spec.
STAGE ?= stage0
trace:
	STAGE=$(STAGE) scripts/gates/traceability.sh

trace-full:
	STAGE= scripts/gates/traceability.sh

nofloat:
	scripts/gates/nofloat.sh

gates-selftest:
	scripts/gates/selftest.sh

# Mutation testing on the domain; run separately from `make ci` (make mutation-ci).
mutation:
	scripts/gates/mutation.sh

mutation-ci: mutation

forge-fmt:
	cd contracts && forge fmt --check

forge-test:
	@# runs `forge test` twice (non-fork, then fork tests against a local anvil --load-state): see scripts/fork/forge-test.sh
	scripts/fork/forge-test.sh

# --ir-minimum is required: plain `forge coverage` fails with stack-too-deep in RefVenue.
forge-cover:
	cd contracts && forge coverage --ir-minimum --report summary

# Regenerates internal/adapters/evm/bindings from the forge artifacts (abigen $(ABIGEN_VERSION)).
bindings:
	scripts/gen-bindings.sh

tools:
	GOBIN=$(CURDIR)/.tools/bin go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	GOBIN=$(CURDIR)/.tools/bin go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)
	GOBIN=$(CURDIR)/.tools/bin go install github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION)
	GOBIN=$(CURDIR)/.tools/bin go install github.com/ethereum/go-ethereum/cmd/abigen@$(ABIGEN_VERSION)

# FR-BT-04: two liqctl backtest runs of one scenario must produce identical bytes.
BT_SCENARIO ?= testdata/scenarios/03_severe_shock.yaml
backtest-determinism:
	go build -o .tools/liqctl-bt ./cmd/liqctl
	.tools/liqctl-bt backtest run $(BT_SCENARIO) -o backtest-determinism-a.out
	.tools/liqctl-bt backtest run $(BT_SCENARIO) -o backtest-determinism-b.out
	cmp backtest-determinism-a.out backtest-determinism-b.out
	@echo "backtest-determinism: identical"

# FR-BL-06: regenerates the committed benchmark report (docs/benchmark/report.md); two runs are byte-identical.
bench:
	go build -o .tools/liqctl-bench ./cmd/liqctl
	.tools/liqctl-bench bench run -o docs/benchmark
