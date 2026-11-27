package archtest_test

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/EggsyOnCode/liqfacility/internal/archtest"
)

const m = archtest.ModulePath

// loadGraph loads the real module with go/packages (non-test imports only).
func loadGraph(t *testing.T) archtest.Graph {
	t.Helper()
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedImports, Tests: false}
	pkgs, err := packages.Load(cfg, m+"/...")
	if err != nil {
		t.Fatalf("packages.Load: %v", err)
	}
	g := archtest.Graph{}
	for _, p := range pkgs {
		for _, e := range p.Errors {
			t.Fatalf("package %s: %v", p.PkgPath, e)
		}
		var imps []string
		for path := range p.Imports {
			imps = append(imps, path)
		}
		g[p.PkgPath] = imps
	}
	if len(g) < 20 {
		t.Fatalf("loaded only %d packages; layout missing?", len(g))
	}
	return g
}

func TestNFR_12_ArchitectureRulesHoldForRepository(t *testing.T) {
	if v := archtest.Check(loadGraph(t)); len(v) > 0 {
		t.Fatalf("architecture violations:\n%s", strings.Join(v, "\n"))
	}
}

func TestNFR_12_RepositoryHasExpectedLayers(t *testing.T) {
	g := loadGraph(t)
	for _, p := range []string{
		"internal/domain/shared", "internal/domain/schedule", "internal/domain/capacity",
		"internal/domain/liquidation", "internal/domain/auction", "internal/domain/escrow",
		"internal/domain/events", "internal/app/capacity", "internal/app/liquidation",
		"internal/app/auction", "internal/app/escrow", "internal/app/scheduler",
		"internal/ports", "internal/adapters/evm/watcher", "internal/backtest/impact",
		"internal/config", "cmd/liqfacility", "cmd/liqctl",
	} {
		if _, ok := g[m+"/"+p]; !ok {
			t.Errorf("package %s missing from layout", p)
		}
	}
}

func TestArch_CheckerDetectsViolations(t *testing.T) {
	cases := []struct {
		name string
		from string
		imp  string
		bad  bool
	}{
		{"domain stdlib ok", "internal/domain/capacity", "math/big", false},
		{"domain third party", "internal/domain/capacity", "gopkg.in/yaml.v3", true},
		{"domain x/tools", "internal/domain/shared", "golang.org/x/tools/go/packages", true},
		{"context imports shared ok", "internal/domain/capacity", m + "/internal/domain/shared", false},
		{"context imports events ok", "internal/domain/liquidation", m + "/internal/domain/events", false},
		{"context imports itself ok", "internal/domain/capacity", m + "/internal/domain/capacity", false},
		{"context imports context", "internal/domain/liquidation", m + "/internal/domain/capacity", true},
		{"context imports context 2", "internal/domain/auction", m + "/internal/domain/escrow", true},
		{"events imports shared ok", "internal/domain/events", m + "/internal/domain/shared", false},
		{"events imports context", "internal/domain/events", m + "/internal/domain/capacity", true},
		{"shared imports events", "internal/domain/shared", m + "/internal/domain/events", true},
		{"domain imports ports", "internal/domain/capacity", m + "/internal/ports", true},
		{"domain imports config", "internal/domain/shared", m + "/internal/config", true},
		{"domain subpackage imports sibling context", "internal/domain/capacity/sub", m + "/internal/domain/auction", true},
		{"app imports domain ok", "internal/app/capacity", m + "/internal/domain/capacity", false},
		{"app imports ports ok", "internal/app/capacity", m + "/internal/ports", false},
		{"app imports app ok", "internal/app/liquidation", m + "/internal/app/capacity", false},
		{"app imports adapters", "internal/app/capacity", m + "/internal/adapters/memstore", true},
		{"app imports nested adapters", "internal/app/capacity", m + "/internal/adapters/evm/watcher", true},
		{"app imports third party", "internal/app/capacity", "github.com/ethereum/go-ethereum", true},
		{"app imports backtest", "internal/app/capacity", m + "/internal/backtest/runner", true},
		{"ports imports domain aggregate ok (D-18)", "internal/ports", m + "/internal/domain/capacity", false},
		{"ports imports adapters", "internal/ports", m + "/internal/adapters/clock", true},
		{"ports imports app", "internal/ports", m + "/internal/app/capacity", true},
		{"ports imports third party", "internal/ports", "github.com/ethereum/go-ethereum", true},
		{"adapters import everything ok", "internal/adapters/evm", "github.com/ethereum/go-ethereum", false},
		{"adapters import app ok", "internal/adapters/http", m + "/internal/app/capacity", false},
		{"cmd imports everything ok", "cmd/liqfacility", m + "/internal/adapters/http", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := archtest.Graph{m + "/" + tc.from: {tc.imp}}
			v := archtest.Check(g)
			if tc.bad && len(v) != 1 {
				t.Fatalf("expected one violation, got %v", v)
			}
			if !tc.bad && len(v) != 0 {
				t.Fatalf("expected no violation, got %v", v)
			}
		})
	}
}

func TestArch_CheckIgnoresPackagesOutsideModule(t *testing.T) {
	g := archtest.Graph{"example.com/other/domain": {"gopkg.in/yaml.v3"}}
	if v := archtest.Check(g); len(v) != 0 {
		t.Fatalf("unexpected %v", v)
	}
}

func TestArch_ViolationsAreSorted(t *testing.T) {
	g := archtest.Graph{
		m + "/internal/domain/shared": {"gopkg.in/yaml.v3", "github.com/a/b"},
		m + "/internal/app/auction":   {m + "/internal/adapters/clock"},
	}
	v := archtest.Check(g)
	if len(v) != 3 {
		t.Fatalf("want 3 violations, got %v", v)
	}
	for i := 1; i < len(v); i++ {
		if v[i-1] > v[i] {
			t.Fatalf("not sorted: %v", v)
		}
	}
}
