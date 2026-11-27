package runner_test

import (
	"errors"
	"math/big"
	"os"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const realPositions = realDir + "/positions.yaml"

func smallPositions(t *testing.T) runner.PositionsFile {
	t.Helper()
	p, err := runner.LoadPositionsFile("testdata/positions_small.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func parsePositions(s string) (runner.PositionsFile, error) {
	return runner.ParsePositions(strings.NewReader(s))
}

func TestD36_ParsePositionsGolden(t *testing.T) {
	p := smallPositions(t)
	if p.Version != 1 || p.AsOf != "2026-11-26" || len(p.Markets) != 2 {
		t.Fatalf("file = %+v", p)
	}
	a, b := p.Markets[0], p.Markets[1]
	if a.ID != "alpha" || a.Protocol != "kamino" || a.Chain != "solana" || a.MaxLTV.Value() != 6000 || a.MaxLTVSource == "" || len(a.Assets) != 2 {
		t.Errorf("alpha = %+v", a)
	}
	if a.Assets[0].Symbol != "TSLA" || !a.Assets[0].CollateralUSD.Equal(money(t, "1000000")) || a.Assets[0].IsPlaceholder() {
		t.Errorf("alpha TSLA = %+v", a.Assets[0])
	}
	if !a.Assets[1].CollateralUSD.Equal(money(t, "500000.5")) || !a.Assets[1].IsPlaceholder() {
		t.Errorf("alpha NVDA = %+v", a.Assets[1])
	}
	if b.ID != "beta" || b.MaxLTV.Value() != 8000 || b.Chain != "base" {
		t.Errorf("beta = %+v", b)
	}
	want := []runner.PlaceholderRef{{Market: "alpha", Asset: "NVDA"}, {Market: "beta", Asset: ""}, {Market: "beta", Asset: "TSLA"}}
	got := p.Placeholders()
	if len(got) != len(want) {
		t.Fatalf("placeholders = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("placeholder %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestD36_PlaceholderPrefix(t *testing.T) {
	if runner.PlaceholderPrefix != "UNVERIFIED placeholder" {
		t.Fatalf("prefix = %q", runner.PlaceholderPrefix)
	}
	if (runner.MarketAsset{Source: "unverified placeholder"}).IsPlaceholder() || (runner.MarketAsset{Source: "see UNVERIFIED placeholder"}).IsPlaceholder() {
		t.Error("the prefix is case-sensitive and must start the source")
	}
	if !(runner.MarketAsset{Source: "UNVERIFIED placeholder"}).IsPlaceholder() || !(runner.MarketAsset{Source: "UNVERIFIED placeholder: x"}).IsPlaceholder() {
		t.Error("a source starting with the prefix is a placeholder")
	}
}

const goodPositions = `version: 1
as_of: "2026-11-26"
markets:
  - id: m
    protocol: kamino
    chain: solana
    max_ltv_bp: 6000
    max_ltv_source: "s"
    assets:
      - symbol: TSLA
        collateral_usd: "1000"
        source: "s"
`

func TestD36_ParsePositionsRejects(t *testing.T) {
	rep := func(old, new string) string { return strings.Replace(goodPositions, old, new, 1) }
	cases := map[string]string{
		"empty document":      "",
		"yaml syntax":         "version: [1",
		"unknown top key":     goodPositions + "extra: 1\n",
		"unknown market key":  rep("    chain: solana\n", "    chain: solana\n    colour: red\n"),
		"unknown asset key":   rep("        source: \"s\"\n", "        source: \"s\"\n        extra: 1\n"),
		"version 2":           rep("version: 1", "version: 2"),
		"version missing":     rep("version: 1\n", ""),
		"no markets":          "version: 1\nas_of: \"x\"\nmarkets: []\n",
		"missing id":          rep("  - id: m\n    protocol", "  - protocol"),
		"empty protocol":      rep("protocol: kamino", "protocol: \"\""),
		"empty chain":         rep("chain: solana", "chain: \"\""),
		"ltv zero":            rep("max_ltv_bp: 6000", "max_ltv_bp: 0"),
		"ltv above 10000":     rep("max_ltv_bp: 6000", "max_ltv_bp: 10001"),
		"ltv negative":        rep("max_ltv_bp: 6000", "max_ltv_bp: -1"),
		"empty ltv source":    rep("max_ltv_source: \"s\"", "max_ltv_source: \"\""),
		"missing ltv source":  rep("    max_ltv_source: \"s\"\n", ""),
		"no assets":           rep("    assets:\n      - symbol: TSLA\n        collateral_usd: \"1000\"\n        source: \"s\"\n", "    assets: []\n"),
		"empty symbol":        rep("symbol: TSLA", "symbol: \"\""),
		"collateral zero":     rep("\"1000\"", "\"0\""),
		"collateral negative": rep("\"1000\"", "\"-5\""),
		"collateral garbage":  rep("\"1000\"", "\"lots\""),
		"collateral 7 dec":    rep("\"1000\"", "\"1000.0000001\""),
		"collateral missing":  rep("        collateral_usd: \"1000\"\n", ""),
		"empty source":        rep("        source: \"s\"\n", "        source: \"\"\n"),
		"missing source":      rep("        source: \"s\"\n", ""),
		"oversized symbol":    rep("symbol: TSLA", "symbol: "+strings.Repeat("A", runner.MaxFieldLen+1)),
		"oversized collat":    rep("\"1000\"", "\""+strings.Repeat("9", runner.MaxFieldLen+1)+"\""),
		"huge digit string":   rep("\"1000\"", "\""+strings.Repeat("9", 2<<20)+"\""),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parsePositions(content); !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
	if _, err := parsePositions(goodPositions); err != nil {
		t.Fatalf("baseline document rejected: %v", err)
	}
}

func TestD36_ParsePositionsDuplicatesAreConflicts(t *testing.T) {
	dupMarket := goodPositions + strings.SplitN(goodPositions, "markets:\n", 2)[1]
	dupAsset := strings.Replace(goodPositions, "        source: \"s\"\n", "        source: \"s\"\n      - symbol: TSLA\n        collateral_usd: \"5\"\n        source: \"s\"\n", 1)
	for name, content := range map[string]string{"market id": dupMarket, "asset symbol": dupAsset} {
		if _, err := parsePositions(content); !errors.Is(err, shared.ErrConflict) {
			t.Errorf("duplicate %s: err = %v, want ErrConflict", name, err)
		}
	}
}

func TestD36_LoadPositionsFileMissing(t *testing.T) {
	if _, err := runner.LoadPositionsFile("testdata/nope.yaml"); err == nil {
		t.Fatal("want error")
	}
}

func TestD36_RealPositionsFile(t *testing.T) {
	p, err := runner.LoadPositionsFile(realPositions)
	if err != nil {
		t.Fatal(err)
	}
	var kamino, aave *runner.LendingMarket
	for i := range p.Markets {
		switch p.Markets[i].Protocol {
		case "kamino":
			kamino = &p.Markets[i]
		case "aave-v4":
			aave = &p.Markets[i]
		}
	}
	if kamino == nil || aave == nil {
		t.Fatalf("markets = %+v, want a Kamino/xStocks market and an Aave V4 Base Equities Hub market", p.Markets)
	}
	if kamino.Chain != "solana" || aave.Chain != "base" {
		t.Errorf("chains = %s / %s", kamino.Chain, aave.Chain)
	}
	if kamino.MaxLTV.Value() != 6000 || strings.HasPrefix(kamino.MaxLTVSource, runner.PlaceholderPrefix) {
		t.Errorf("Kamino max LTV = %d (%q); the SRS documents 60%%", kamino.MaxLTV.Value(), kamino.MaxLTVSource)
	}
	have := map[string]bool{}
	for _, a := range aave.Assets {
		have[a.Symbol] = true
	}
	if !have["TSLA"] || !have["NVDA"] {
		t.Errorf("Aave hub assets = %v, want TSLA and NVDA (D-36)", have)
	}
	for _, m := range p.Markets {
		for _, a := range m.Assets {
			if a.CollateralUSD.Sign() <= 0 || a.Source == "" {
				t.Errorf("%s %s: %+v", m.ID, a.Symbol, a)
			}
		}
	}
}

func TestD36_PlaceholderTotalsAreRecordedAsProvisionalDecision(t *testing.T) {
	p, err := runner.LoadPositionsFile(realPositions)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Placeholders()) == 0 {
		t.Skip("every total is verified")
	}
	raw, err := os.ReadFile("../../../docs/decisions.md")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "PROVISIONAL D-") && strings.Contains(line, "positions.yaml") && strings.Contains(line, "UNVERIFIED") {
			found = true
		}
	}
	if !found {
		t.Fatal("positions.yaml has UNVERIFIED placeholders but docs/decisions.md has no PROVISIONAL line naming positions.yaml and UNVERIFIED (D-36 reporting)")
	}
}

func TestD36_DefaultConfigPointsAtTheRealFile(t *testing.T) {
	d := config.Default().Backtest
	if d.PositionsFile != "testdata/weekends/positions.yaml" {
		t.Fatalf("PositionsFile = %q", d.PositionsFile)
	}
	if _, err := os.Stat("../../../" + d.PositionsFile); err != nil {
		t.Fatal(err)
	}
	if d.LTV.StartBP != 5000 || d.LTV.EndBP != 0 || d.LTV.Buckets != 5 {
		t.Errorf("default LTV distribution = %+v (D-36: 50%% up to each market's maximum)", d.LTV)
	}
}

// Derivation

func defaultLTV() config.LTVDistribution { return config.Default().Backtest.LTV }

func TestD36_DerivePositionsDefaultDistribution(t *testing.T) {
	got, err := runner.DerivePositions(smallPositions(t), defaultLTV())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 15 {
		t.Fatalf("positions = %d, want 15 (3 assets x 5 buckets)", len(got))
	}
	type row struct {
		market, asset string
		bucket        int
		ltv           int64
		coll, debt    string
	}
	want := []row{
		{"alpha", "TSLA", 0, 5000, "200000", "100000"},
		{"alpha", "TSLA", 1, 5250, "200000", "105000"},
		{"alpha", "TSLA", 2, 5500, "200000", "110000"},
		{"alpha", "TSLA", 3, 5750, "200000", "115000"},
		{"alpha", "TSLA", 4, 6000, "200000", "120000"},
		{"alpha", "NVDA", 0, 5000, "100000.1", "50000.05"},
		{"alpha", "NVDA", 1, 5250, "100000.1", "52500.0525"},
		{"alpha", "NVDA", 2, 5500, "100000.1", "55000.055"},
		{"alpha", "NVDA", 3, 5750, "100000.1", "57500.0575"},
		{"alpha", "NVDA", 4, 6000, "100000.1", "60000.06"},
		{"beta", "TSLA", 0, 5000, "400000", "200000"},
		{"beta", "TSLA", 1, 5750, "400000", "230000"},
		{"beta", "TSLA", 2, 6500, "400000", "260000"},
		{"beta", "TSLA", 3, 7250, "400000", "290000"},
		{"beta", "TSLA", 4, 8000, "400000", "320000"},
	}
	for i, w := range want {
		g := got[i]
		if g.Market != w.market || g.Asset != w.asset || g.Bucket != w.bucket || g.LTV.Value() != w.ltv || !g.Collateral.Equal(money(t, w.coll)) || !g.Debt.Equal(money(t, w.debt)) {
			t.Errorf("position %d = %+v, want %+v", i, g, w)
		}
	}
	if got[0].Protocol != "kamino" || got[10].Protocol != "aave-v4" {
		t.Errorf("protocols = %s / %s", got[0].Protocol, got[10].Protocol)
	}
}

func TestD36_DeriveRemainderGoesToLastBucketAndDebtRoundsDown(t *testing.T) {
	p, err := parsePositions(strings.Replace(goodPositions, "\"1000\"", "\"0.000007\"", 1))
	if err != nil {
		t.Fatal(err)
	}
	got, err := runner.DerivePositions(p, config.LTVDistribution{StartBP: 5000, EndBP: 5000, Buckets: 3})
	if err != nil {
		t.Fatal(err)
	}
	wantColl := []string{"0.000002", "0.000002", "0.000003"}
	wantDebt := []string{"0.000001", "0.000001", "0.000001"} // 3 * 0.5 = 1.5 micro rounds down
	for i := range got {
		if !got[i].Collateral.Equal(money(t, wantColl[i])) || !got[i].Debt.Equal(money(t, wantDebt[i])) {
			t.Errorf("bucket %d collateral %v debt %v, want %s / %s", i, got[i].Collateral, got[i].Debt, wantColl[i], wantDebt[i])
		}
	}
}

func TestD36_DeriveExplicitEndAndSingleBucket(t *testing.T) {
	p := smallPositions(t)
	got, err := runner.DerivePositions(p, config.LTVDistribution{StartBP: 3000, EndBP: 4000, Buckets: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].LTV.Value() != 3000 || got[1].LTV.Value() != 3500 || got[2].LTV.Value() != 4000 || len(got) != 9 {
		t.Errorf("ltvs = %d %d %d (n=%d)", got[0].LTV.Value(), got[1].LTV.Value(), got[2].LTV.Value(), len(got))
	}
	one, err := runner.DerivePositions(p, config.LTVDistribution{StartBP: 4500, EndBP: 0, Buckets: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 3 || one[0].LTV.Value() != 4500 || !one[0].Collateral.Equal(money(t, "1000000")) || !one[0].Debt.Equal(money(t, "450000")) {
		t.Errorf("single bucket = %+v", one[0])
	}
}

func TestD36_DeriveClampsToMarketMaximum(t *testing.T) {
	p := smallPositions(t)
	// End above the market max is clamped (alpha max 60%).
	got, err := runner.DerivePositions(p, config.LTVDistribution{StartBP: 5000, EndBP: 9000, Buckets: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].LTV.Value() != 5000 || got[1].LTV.Value() != 5500 || got[2].LTV.Value() != 6000 {
		t.Errorf("alpha ltvs = %d %d %d, want 5000 5500 6000", got[0].LTV.Value(), got[1].LTV.Value(), got[2].LTV.Value())
	}
	// beta (max 80%) is not clamped by the same distribution until 8000.
	if b := got[len(got)-1]; b.Market != "beta" || b.LTV.Value() != 8000 {
		t.Errorf("last beta bucket = %+v", b)
	}
	// Start above the market max collapses to the max: every bucket sits at it.
	high, err := runner.DerivePositions(p, config.LTVDistribution{StartBP: 7000, EndBP: 0, Buckets: 3})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ { // alpha: two assets x 3 buckets
		if high[i].LTV.Value() != 6000 {
			t.Errorf("alpha bucket %d ltv = %d, want 6000", i, high[i].LTV.Value())
		}
	}
	if high[6].LTV.Value() != 7000 || high[8].LTV.Value() != 8000 {
		t.Errorf("beta ltvs = %d..%d, want 7000..8000", high[6].LTV.Value(), high[8].LTV.Value())
	}
}

func TestD36_DeriveRejectsBadDistributions(t *testing.T) {
	p := smallPositions(t)
	for name, d := range map[string]config.LTVDistribution{
		"zero buckets":        {StartBP: 5000, Buckets: 0},
		"negative buckets":    {StartBP: 5000, Buckets: -1},
		"zero start":          {StartBP: 0, Buckets: 5},
		"negative start":      {StartBP: -1, Buckets: 5},
		"start above 10000":   {StartBP: 10001, Buckets: 5},
		"end above 10000":     {StartBP: 5000, EndBP: 10001, Buckets: 5},
		"negative end":        {StartBP: 5000, EndBP: -1, Buckets: 5},
		"end below start":     {StartBP: 5000, EndBP: 4000, Buckets: 5},
		"clamped end < start": {StartBP: 8000, EndBP: 7000, Buckets: 2},
	} {
		if _, err := runner.DerivePositions(p, d); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestD36_DeriveIsDeterministic(t *testing.T) {
	p := smallPositions(t)
	a, err1 := runner.DerivePositions(p, defaultLTV())
	b, err2 := runner.DerivePositions(p, defaultLTV())
	if err1 != nil || err2 != nil || len(a) != len(b) {
		t.Fatal(err1, err2)
	}
	for i := range a {
		if a[i].Market != b[i].Market || a[i].Asset != b[i].Asset || a[i].Bucket != b[i].Bucket || a[i].LTV.Value() != b[i].LTV.Value() || !a[i].Collateral.Equal(b[i].Collateral) || !a[i].Debt.Equal(b[i].Debt) {
			t.Fatalf("position %d differs", i)
		}
	}
}

func TestD36_PropertyDerivationConservesCollateralAndRespectsLTVBounds(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		micros := rapid.Int64Range(1, 1_000_000_000_000_000).Draw(rt, "micros")
		maxLTV := rapid.IntRange(100, 10000).Draw(rt, "max")
		start := rapid.IntRange(1, 10000).Draw(rt, "start")
		buckets := rapid.IntRange(1, 25).Draw(rt, "buckets")
		coll, _ := shared.NewMoney(big.NewInt(micros))
		doc := strings.NewReplacer("\"1000\"", "\""+coll.String()+"\"", "max_ltv_bp: 6000", "max_ltv_bp: "+itoa(maxLTV)).Replace(goodPositions)
		p, err := parsePositions(doc)
		if err != nil {
			rt.Fatal(err)
		}
		got, err := runner.DerivePositions(p, config.LTVDistribution{StartBP: start, EndBP: 0, Buckets: buckets})
		if err != nil {
			rt.Fatal(err)
		}
		sum := new(big.Int)
		prev := int64(0)
		for i, g := range got {
			sum.Add(sum, g.Collateral.Micros())
			if g.LTV.Value() > int64(maxLTV) || g.LTV.Value() < prev {
				rt.Fatalf("bucket %d ltv %d (max %d, prev %d)", i, g.LTV.Value(), maxLTV, prev)
			}
			prev = g.LTV.Value()
			if g.Debt.Cmp(g.Collateral) > 0 {
				rt.Fatalf("bucket %d debt %v above collateral %v", i, g.Debt, g.Collateral)
			}
			// debt = floor(collateral * ltv / 10000)
			exp := new(big.Int).Mul(g.Collateral.Micros(), big.NewInt(g.LTV.Value()))
			exp.Div(exp, big.NewInt(10000))
			if g.Debt.Micros().Cmp(exp) != 0 {
				rt.Fatalf("bucket %d debt %v, want %v micro", i, g.Debt, exp)
			}
		}
		if sum.Cmp(big.NewInt(micros)) != 0 {
			rt.Fatalf("collateral sum %v, want %d", sum, micros)
		}
		if len(got) != buckets {
			rt.Fatalf("buckets = %d, want %d", len(got), buckets)
		}
	})
}

func TestD36_SensitivityRuns(t *testing.T) {
	p := smallPositions(t)
	d := defaultLTV() // sensitivity starts 3000, 5000, 7000
	runs, err := runner.SensitivityRuns(p, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 3 || runs[0].StartBP != 3000 || runs[1].StartBP != 5000 || runs[2].StartBP != 7000 {
		t.Fatalf("runs = %+v", runs)
	}
	base, err := runner.DerivePositions(p, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs[1].Positions) != len(base) {
		t.Fatal("the 5000 run must equal the default derivation")
	}
	for i := range base {
		if base[i].LTV.Value() != runs[1].Positions[i].LTV.Value() || !base[i].Debt.Equal(runs[1].Positions[i].Debt) {
			t.Fatalf("5000 run differs from the default at %d", i)
		}
	}
	if runs[0].Positions[0].LTV.Value() != 3000 || runs[0].Positions[4].LTV.Value() != 6000 {
		t.Errorf("3000 run alpha TSLA = %d..%d, want 3000..6000", runs[0].Positions[0].LTV.Value(), runs[0].Positions[4].LTV.Value())
	}
	for i := 0; i < 10; i++ {
		if runs[2].Positions[i].LTV.Value() != 6000 {
			t.Errorf("7000 run alpha position %d ltv = %d, want clamped 6000", i, runs[2].Positions[i].LTV.Value())
		}
	}
	total := func(ps []runner.BucketPosition) *big.Int {
		s := new(big.Int)
		for _, x := range ps {
			s.Add(s, x.Debt.Micros())
		}
		return s
	}
	if !(total(runs[0].Positions).Cmp(total(runs[1].Positions)) < 0 && total(runs[1].Positions).Cmp(total(runs[2].Positions)) < 0) {
		t.Error("total debt must rise with the start LTV")
	}
}

func TestD36_SensitivityRunsErrors(t *testing.T) {
	p := smallPositions(t)
	d := defaultLTV()
	d.SensitivityStartBPs = nil
	if _, err := runner.SensitivityRuns(p, d); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("no starts err = %v, want ErrInvalidValue", err)
	}
	d.SensitivityStartBPs = []int{3000, 0}
	if _, err := runner.SensitivityRuns(p, d); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid start err = %v, want ErrInvalidValue", err)
	}
}

func TestD36_RealPositionsDeriveWithDefaultsAndSensitivity(t *testing.T) {
	p, err := runner.LoadPositionsFile(realPositions)
	if err != nil {
		t.Fatal(err)
	}
	got, err := runner.DerivePositions(p, defaultLTV())
	if err != nil {
		t.Fatal(err)
	}
	assets := 0
	for _, m := range p.Markets {
		assets += len(m.Assets)
	}
	if len(got) != assets*defaultLTV().Buckets {
		t.Fatalf("positions = %d, want %d", len(got), assets*defaultLTV().Buckets)
	}
	for _, g := range got {
		if g.Collateral.Sign() <= 0 || g.Debt.Sign() <= 0 || g.LTV.Value() < 5000 {
			t.Fatalf("position %+v", g)
		}
	}
	runs, err := runner.SensitivityRuns(p, defaultLTV())
	if err != nil || len(runs) != 3 {
		t.Fatalf("runs = %d, %v", len(runs), err)
	}
}
