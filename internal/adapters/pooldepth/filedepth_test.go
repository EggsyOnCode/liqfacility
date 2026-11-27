package pooldepth_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/pooldepth"
	"github.com/EggsyOnCode/liqfacility/internal/backtest/impact"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

const (
	curvesHeader = "snapshot_utc,venue,symbol,market,sale_usd,tokens_sold,filled_fraction,proceeds_usd,avg_price,ref_price,impact_pct,venue_reported_impact,route"
	goodRow      = "2026-11-26T23:39:04+00:00,kraken,TSLA,TSLAxUSD,50000,130.616510,1.000000,49848.50,381.6401,382.8000,-0.003030,,book levels=85"
	realCurves   = "../../../testdata/pools/impact_curves.csv"
	smallCurves  = "testdata/curves_small.csv"
)

func tslaAsset(t tb) shared.AssetID { return asset(t, "TSLA", "base", "0xtsla") }

func mustDepth(t *testing.T, src ports.ImpactSource, path string) *pooldepth.FileDepth {
	t.Helper()
	d, err := pooldepth.OpenFileDepth(src, path)
	if err != nil {
		t.Fatalf("OpenFileDepth(%s): %v", path, err)
	}
	return d
}

func snapshot(t *testing.T, d *pooldepth.FileDepth, a shared.AssetID, at time.Time) ports.PoolSnapshot {
	t.Helper()
	s, err := d.Snapshot(context.Background(), a, at)
	if err != nil {
		t.Fatalf("Snapshot(%v, %v): %v", a, at, err)
	}
	return s
}

func TestFR_BL_05_SnapshotKrakenGolden(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceKrakenBook, smallCurves)
	a := tslaAsset(t)
	s := snapshot(t, d, a, utc("2026-11-26T23:39:04Z"))
	if !s.Asset.Equal(a) {
		t.Errorf("asset = %v, want the requested asset %v", s.Asset, a)
	}
	if s.Source != ports.ImpactSourceKrakenBook || s.Route != "book levels=85" || !s.CapturedAt.Equal(utc("2026-11-26T23:39:04Z")) || s.CapturedAt.Location() != time.UTC {
		t.Errorf("header = %+v", s)
	}
	if !s.ReferencePrice.Equal(price(t, "382.8")) {
		t.Errorf("reference = %v", s.ReferencePrice)
	}
	want := []struct {
		sale, tokens, proceeds, avg string
		filled, impact              int64
	}{
		{"50000", "130.61651", "49848.5", "381.6401", 10000, 30},
		{"250000", "653.08255", "246693.31", "377.7368", 10000, 132},
		// tokens_sold is the intended quantity in the file; the point holds what was sold:
		// 2612.330199 * 0.437251 = 1142.243991842949.
		{"1000000", "1142.243991842949", "302684.39", "264.9912", 4372, 3077},
	}
	if len(s.Points) != len(want) {
		t.Fatalf("points = %d, want %d (ascending, rows were out of order in the file)", len(s.Points), len(want))
	}
	for i, w := range want {
		p := s.Points[i]
		if !p.SaleSize.Equal(money(t, w.sale)) || !p.TokensSold.Equal(qty(t, w.tokens)) || !p.Proceeds.Equal(money(t, w.proceeds)) || !p.AveragePrice.Equal(price(t, w.avg)) {
			t.Errorf("point %d = sale %v tokens %v proceeds %v avg %v", i, p.SaleSize, p.TokensSold, p.Proceeds, p.AveragePrice)
		}
		if p.FilledFraction.Value() != w.filled || p.Impact.Value() != w.impact {
			t.Errorf("point %d filled %d impact %d, want %d / %d", i, p.FilledFraction.Value(), p.Impact.Value(), w.filled, w.impact)
		}
	}
}

func TestFR_BL_05_SnapshotJupiterGolden(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceJupiterQuote, smallCurves)
	s := snapshot(t, d, tslaAsset(t), utc("2026-11-27T00:00:00Z"))
	if s.Source != ports.ImpactSourceJupiterQuote || len(s.Points) != 3 {
		t.Errorf("header = %+v", s)
	}
	if !s.CapturedAt.Equal(utc("2026-11-26T23:39:05Z")) || !s.ReferencePrice.Equal(price(t, "382.5749")) {
		t.Errorf("captured %v reference %v", s.CapturedAt, s.ReferencePrice)
	}
	wantImpact := []int64{25, 239, 4068}
	for i, w := range wantImpact {
		if s.Points[i].Impact.Value() != w || s.Points[i].FilledFraction.Value() != 10000 {
			t.Errorf("point %d impact %d filled %d, want %d / 10000", i, s.Points[i].Impact.Value(), s.Points[i].FilledFraction.Value(), w)
		}
	}
	if s.Route == "" {
		t.Error("route must carry the Jupiter route text of a row")
	}
}

func TestFR_BL_05_SnapshotPicksLatestAtOrBefore(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceKrakenBook, smallCurves)
	a := tslaAsset(t)
	cases := []struct {
		at   string
		want string
	}{
		{"2026-11-26T23:39:04Z", "2026-11-26T23:39:04Z"},
		{"2026-11-27T11:59:59Z", "2026-11-26T23:39:04Z"},
		{"2026-11-27T12:00:00Z", "2026-11-27T12:00:00Z"},
		{"2030-01-01T00:00:00Z", "2026-11-27T12:00:00Z"},
	}
	for _, tc := range cases {
		s := snapshot(t, d, a, utc(tc.at))
		if !s.CapturedAt.Equal(utc(tc.want)) {
			t.Errorf("at %s: captured %v, want %s", tc.at, s.CapturedAt, tc.want)
		}
	}
	latest := snapshot(t, d, a, utc("2030-01-01T00:00:00Z"))
	if len(latest.Points) != 2 || latest.Points[0].Impact.Value() != 52 || latest.Points[1].Impact.Value() != 314 || !latest.ReferencePrice.Equal(price(t, "382")) {
		t.Errorf("second snapshot = %+v", latest)
	}
}

func TestFR_BL_05_SnapshotNotFound(t *testing.T) {
	kraken := mustDepth(t, ports.ImpactSourceKrakenBook, smallCurves)
	jup := mustDepth(t, ports.ImpactSourceJupiterQuote, smallCurves)
	ctx := context.Background()
	cases := map[string]struct {
		d  *pooldepth.FileDepth
		a  shared.AssetID
		at time.Time
	}{
		"before the first capture": {kraken, tslaAsset(t), utc("2026-11-26T23:39:03Z")},
		"symbol absent":            {kraken, asset(t, "META", "base", "0xmeta"), utc("2030-01-01T00:00:00Z")},
		"symbol of another source": {jup, asset(t, "NVDA", "base", "0xnvda"), utc("2030-01-01T00:00:00Z")},
		"zero time":                {kraken, tslaAsset(t), time.Time{}},
	}
	for name, tc := range cases {
		if _, err := tc.d.Snapshot(ctx, tc.a, tc.at); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: err = %v, want ErrNotFound", name, err)
		}
	}
}

func TestFR_BL_05_SnapshotMatchesSymbolNotChain(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceKrakenBook, smallCurves)
	for _, chain := range []string{"base", "solana", "ethereum"} {
		a := asset(t, "TSLA", chain, "0x1234")
		if s := snapshot(t, d, a, utc("2026-11-26T23:39:04Z")); !s.Asset.Equal(a) {
			t.Errorf("chain %s: asset = %v", chain, s.Asset)
		}
	}
}

func TestFR_BL_05_SnapshotInvalidAssetAndCancelledContext(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceKrakenBook, smallCurves)
	if _, err := d.Snapshot(context.Background(), shared.AssetID{}, utc("2030-01-01T00:00:00Z")); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("invalid asset err = %v, want ErrInvalidValue", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := d.Snapshot(ctx, tslaAsset(t), utc("2030-01-01T00:00:00Z")); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled ctx err = %v, want context.Canceled", err)
	}
}

func TestFR_BL_05_SnapshotsAreIndependentCopies(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceKrakenBook, smallCurves)
	a := tslaAsset(t)
	at := utc("2026-11-26T23:39:04Z")
	first := snapshot(t, d, a, at)
	want := render(first)
	first.Points[0] = ports.ImpactPoint{}
	first.Points = first.Points[:1]
	if got := render(snapshot(t, d, a, at)); got != want {
		t.Fatalf("mutating a returned snapshot changed the adapter state:\n%s\nvs\n%s", got, want)
	}
}

func TestFR_BL_05_SnapshotsAreDeterministic(t *testing.T) {
	a := render(snapshot(t, mustDepth(t, ports.ImpactSourceKrakenBook, realCurves), tslaAsset(t), utc("2030-01-01T00:00:00Z")))
	b := render(snapshot(t, mustDepth(t, ports.ImpactSourceKrakenBook, realCurves), tslaAsset(t), utc("2030-01-01T00:00:00Z")))
	if a != b {
		t.Fatalf("two loads differ:\n%s\n%s", a, b)
	}
}

func TestFR_BL_05_ImpactClampsToZeroWhenAverageBeatsReference(t *testing.T) {
	row := "2026-11-26T23:39:04+00:00,kraken,TSLA,TSLAxUSD,50000,130.616510,1.000000,50000.00,383.0000,382.8000,0.000522,,r"
	d := newDepth(t, ports.ImpactSourceKrakenBook, curvesHeader+"\n"+row+"\n")
	s := snapshot(t, d, tslaAsset(t), utc("2030-01-01T00:00:00Z"))
	if s.Points[0].Impact.Value() != 0 {
		t.Fatalf("impact = %d, want 0 (never negative)", s.Points[0].Impact.Value())
	}
}

func TestFR_BL_05_ImpactRoundsDown(t *testing.T) {
	// avg/ref = 0.99697 -> exactly 30.3bp -> 30; 0.99299.. -> 70.0..: use 99.2999 / 100 = 70.01bp -> 70
	// and 99.9999 / 100 = 0.01bp -> 0 (never rounds up to 1).
	rows := []string{
		"2026-11-26T23:39:04+00:00,kraken,TSLA,TSLAxUSD,50000,500,1.000000,49650.00,99.2999,100.0000,-0.007001,,r",
		"2026-11-26T23:39:04+00:00,kraken,TSLA,TSLAxUSD,60000,600,1.000000,59999.94,99.9999,100.0000,-0.000001,,r",
	}
	d := newDepth(t, ports.ImpactSourceKrakenBook, curvesHeader+"\n"+strings.Join(rows, "\n")+"\n")
	s := snapshot(t, d, tslaAsset(t), utc("2030-01-01T00:00:00Z"))
	if s.Points[0].Impact.Value() != 70 || s.Points[1].Impact.Value() != 0 {
		t.Fatalf("impacts = %d, %d; want 70, 0", s.Points[0].Impact.Value(), s.Points[1].Impact.Value())
	}
}

func TestFR_BL_05_StrictParsingRejects(t *testing.T) {
	cases := map[string]string{
		"empty file":          "",
		"wrong header":        strings.Replace(curvesHeader, "sale_usd", "sale", 1) + "\n" + goodRow + "\n",
		"missing column":      "snapshot_utc,venue,symbol\n2026-11-26T23:39:04+00:00,kraken,TSLA\n",
		"extra column":        curvesHeader + ",extra\n" + goodRow + ",x\n",
		"short row":           curvesHeader + "\n" + "2026-11-26T23:39:04+00:00,kraken,TSLA\n",
		"long row":            curvesHeader + "\n" + goodRow + ",extra\n",
		"unknown venue":       curvesHeader + "\n" + strings.Replace(goodRow, ",kraken,", ",binance,", 1) + "\n",
		"bad timestamp":       curvesHeader + "\n" + strings.Replace(goodRow, "2026-11-26T23:39:04+00:00", "yesterday", 1) + "\n",
		"timestamp no zone":   curvesHeader + "\n" + strings.Replace(goodRow, "2026-11-26T23:39:04+00:00", "2026-11-26T23:39:04", 1) + "\n",
		"empty symbol":        curvesHeader + "\n" + strings.Replace(goodRow, ",TSLA,", ",,", 1) + "\n",
		"sale not a number":   curvesHeader + "\n" + strings.Replace(goodRow, ",50000,", ",5e4,", 1) + "\n",
		"sale zero":           curvesHeader + "\n" + strings.Replace(goodRow, ",50000,", ",0,", 1) + "\n",
		"sale negative":       curvesHeader + "\n" + strings.Replace(goodRow, ",50000,", ",-50000,", 1) + "\n",
		"tokens negative":     curvesHeader + "\n" + strings.Replace(goodRow, ",130.616510,", ",-1,", 1) + "\n",
		"fraction above one":  curvesHeader + "\n" + strings.Replace(goodRow, ",1.000000,", ",1.000001,", 1) + "\n",
		"fraction negative":   curvesHeader + "\n" + strings.Replace(goodRow, ",1.000000,", ",-0.1,", 1) + "\n",
		"fraction 7 decimals": curvesHeader + "\n" + strings.Replace(goodRow, ",1.000000,", ",0.9999999,", 1) + "\n",
		"avg 7 decimals":      curvesHeader + "\n" + strings.Replace(goodRow, ",381.6401,", ",381.6401001,", 1) + "\n",
		"avg empty":           curvesHeader + "\n" + strings.Replace(goodRow, ",381.6401,", ",,", 1) + "\n",
		"ref zero":            curvesHeader + "\n" + strings.Replace(goodRow, ",382.8000,", ",0,", 1) + "\n",
		"ref empty":           curvesHeader + "\n" + strings.Replace(goodRow, ",382.8000,", ",,", 1) + "\n",
		"proceeds garbage":    curvesHeader + "\n" + strings.Replace(goodRow, ",49848.50,", ",abc,", 1) + "\n",
		"bare quote":          curvesHeader + "\n" + strings.Replace(goodRow, "book levels=85", "bo\"ok", 1) + "\n",
		"hex number":          curvesHeader + "\n" + strings.Replace(goodRow, ",50000,", ",0x50,", 1) + "\n",
		"plus sign":           curvesHeader + "\n" + strings.Replace(goodRow, ",50000,", ",+50000,", 1) + "\n",
		"leading space":       curvesHeader + "\n" + strings.Replace(goodRow, ",50000,", ", 50000,", 1) + "\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(content))
			if !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("err = %v, want ErrInvalidValue", err)
			}
		})
	}
}

func TestFR_BL_05_RowsOfOtherSourceAreValidatedToo(t *testing.T) {
	bad := strings.Replace(goodRow, ",kraken,", ",jupiter-solana,", 1)
	bad = strings.Replace(bad, ",50000,", ",nope,", 1)
	_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(curvesHeader+"\n"+goodRow+"\n"+bad+"\n"))
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("a malformed row of the other source must still fail the file: err = %v", err)
	}
}

func TestFR_BL_05_InvalidSourceRejected(t *testing.T) {
	for _, src := range []ports.ImpactSource{"", "bogus"} {
		if _, err := pooldepth.NewFileDepth(src, strings.NewReader(curvesHeader+"\n"+goodRow+"\n")); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("source %q err = %v, want ErrInvalidValue", src, err)
		}
	}
}

func TestFR_BL_05_DuplicateRowIsConflict(t *testing.T) {
	_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(curvesHeader+"\n"+goodRow+"\n"+goodRow+"\n"))
	if !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
}

func TestFR_BL_05_InconsistentReferenceInOneSnapshotRejected(t *testing.T) {
	other := strings.Replace(strings.Replace(goodRow, ",50000,", ",250000,", 1), ",382.8000,", ",383.0000,", 1)
	_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(curvesHeader+"\n"+goodRow+"\n"+other+"\n"))
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue (one snapshot, two reference prices)", err)
	}
}

func TestFR_BL_05_HeaderOnlyFileHasNoSnapshots(t *testing.T) {
	d := newDepth(t, ports.ImpactSourceKrakenBook, curvesHeader+"\n")
	if _, err := d.Snapshot(context.Background(), tslaAsset(t), utc("2030-01-01T00:00:00Z")); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestFR_BL_05_OpenFileDepthMissingFile(t *testing.T) {
	if _, err := pooldepth.OpenFileDepth(ports.ImpactSourceKrakenBook, "testdata/does_not_exist.csv"); err == nil {
		t.Fatal("want an error for a missing file")
	}
}

// Input bounds (kernel verifier note): a digit string must not reach big-number parsing unbounded.

func TestNFR_08_OversizedFieldRejected(t *testing.T) {
	for name, row := range map[string]string{
		"sale":   strings.Replace(goodRow, ",50000,", ","+strings.Repeat("9", pooldepth.MaxFieldLen+1)+",", 1),
		"tokens": strings.Replace(goodRow, ",130.616510,", ","+strings.Repeat("9", pooldepth.MaxFieldLen+1)+",", 1),
		"route":  strings.Replace(goodRow, "book levels=85", strings.Repeat("x", pooldepth.MaxFieldLen+1), 1),
	} {
		_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(curvesHeader+"\n"+row+"\n"))
		if !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("%s: err = %v, want ErrInvalidValue", name, err)
		}
	}
}

func TestNFR_08_FieldAtMaxLenIsLengthAccepted(t *testing.T) {
	// A route of exactly MaxFieldLen bytes is fine; only longer fields are cut off.
	row := strings.Replace(goodRow, "book levels=85", strings.Repeat("x", pooldepth.MaxFieldLen), 1)
	if _, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(curvesHeader+"\n"+row+"\n")); err != nil {
		t.Fatalf("a field of MaxFieldLen bytes must be accepted: %v", err)
	}
}

func TestNFR_08_HugeDigitStringIsRejectedQuickly(t *testing.T) {
	huge := strings.Repeat("7", 2<<20) // 2 MiB of digits
	row := strings.Replace(goodRow, ",50000,", ","+huge+",", 1)
	start := time.Now()
	_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(curvesHeader+"\n"+row+"\n"))
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("took %v: the length check must come before number parsing", d)
	}
}

func TestNFR_08_TooManyRowsRejected(t *testing.T) {
	var b strings.Builder
	b.WriteString(curvesHeader + "\n")
	for i := 0; i < pooldepth.MaxRows+1; i++ {
		fmt.Fprintf(&b, "2026-11-26T23:39:04+00:00,kraken,TSLA,TSLAxUSD,%d,1.000000,1.000000,1.00,1.0000,1.0000,0.000000,,r\n", i+1)
	}
	_, err := pooldepth.NewFileDepth(ports.ImpactSourceKrakenBook, strings.NewReader(b.String()))
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
}

// Golden: the committed measurements (testdata/pools/impact_curves.csv), computed
// independently with exact decimal arithmetic.

type goldenPoint struct{ sale, impact, filled int64 }

var goldenCurves = map[ports.ImpactSource]map[string]struct {
	ref    string
	points []goldenPoint
}{
	ports.ImpactSourceKrakenBook: {
		"TSLA": {"382.8", []goldenPoint{{50000, 30, 10000}, {250000, 132, 10000}, {1000000, 3077, 4372}}},
		"NVDA": {"150.535", []goldenPoint{{50000, 25, 10000}, {250000, 92, 10000}, {1000000, 1422, 10000}}},
		"META": {"611.23", []goldenPoint{{50000, 18, 10000}, {250000, 3601, 5781}, {1000000, 3601, 1445}}},
	},
	ports.ImpactSourceJupiterQuote: {
		"TSLA": {"382.5749", []goldenPoint{{50000, 25, 10000}, {250000, 239, 10000}, {1000000, 4068, 10000}}},
		"NVDA": {"150.7974", []goldenPoint{{50000, 15, 10000}, {250000, 120, 10000}, {1000000, 4180, 10000}}},
		"META": {"612.7373", []goldenPoint{{50000, 78, 10000}, {250000, 523, 10000}, {1000000, 7004, 10000}}},
	},
}

func TestFR_BL_05_RealCurvesGolden(t *testing.T) {
	for src, bySym := range goldenCurves {
		d := mustDepth(t, src, realCurves)
		for sym, g := range bySym {
			s := snapshot(t, d, asset(t, sym, "base", "0x1"), utc("2030-01-01T00:00:00Z"))
			if !s.ReferencePrice.Equal(price(t, g.ref)) || s.Source != src {
				t.Errorf("%s %s: reference %v source %s", src, sym, s.ReferencePrice, s.Source)
			}
			if len(s.Points) != 3 {
				t.Fatalf("%s %s: %d points", src, sym, len(s.Points))
			}
			for i, w := range g.points {
				p := s.Points[i]
				if !p.SaleSize.Equal(money(t, fmt.Sprint(w.sale))) || p.Impact.Value() != w.impact || p.FilledFraction.Value() != w.filled {
					t.Errorf("%s %s point %d: sale %v impact %d filled %d, want %d / %d / %d", src, sym, i, p.SaleSize, p.Impact.Value(), p.FilledFraction.Value(), w.sale, w.impact, w.filled)
				}
			}
			if _, err := impact.NewCurve(s); err != nil {
				t.Errorf("%s %s: committed curve rejected by the impact model: %v", src, sym, err)
			}
		}
	}
}

func TestD33_RealCurveSweepEndToEnd(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceKrakenBook, realCurves)
	c, err := impact.NewCurve(snapshot(t, d, tslaAsset(t), utc("2030-01-01T00:00:00Z")))
	if err != nil {
		t.Fatal(err)
	}
	// $150k lies between the 50k (30bp) and 250k (132bp) measurements: the lower impact.
	res, err := c.Sweep(money(t, "150000"), impact.DefaultSweep())
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Impact.Value() != 15 || res[1].Impact.Value() != 30 || res[2].Impact.Value() != 60 || res[1].Region != impact.RegionInterpolated {
		t.Errorf("150k sweep = %d/%d/%d region %s, want 15/30/60 interpolated", res[0].Impact.Value(), res[1].Impact.Value(), res[2].Impact.Value(), res[1].Region)
	}
	// $2M is beyond the largest measurement: the 1M impact held, fill scaled to the visible depth.
	far, err := c.Evaluate(money(t, "2000000"), impact.DefaultSweep()[1])
	if err != nil {
		t.Fatal(err)
	}
	if far.Region != impact.RegionExtrapolated || far.Impact.Value() != 3077 || far.FilledFraction.Value() != 2186 {
		t.Errorf("2M = region %s impact %d filled %d, want extrapolated 3077 / 2186", far.Region, far.Impact.Value(), far.FilledFraction.Value())
	}
}

func TestD33_JupiterMETA2xCapsAtFullLoss(t *testing.T) {
	d := mustDepth(t, ports.ImpactSourceJupiterQuote, realCurves)
	c, err := impact.NewCurve(snapshot(t, d, asset(t, "META", "base", "0x1"), utc("2030-01-01T00:00:00Z")))
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.Evaluate(money(t, "1000000"), impact.DefaultSweep()[2])
	if err != nil {
		t.Fatal(err)
	}
	if r.BaseImpact.Value() != 7004 || r.Impact.Value() != 10000 || !r.Proceeds.IsZero() {
		t.Errorf("base %d impact %d proceeds %v, want 7004 / 10000 / 0", r.BaseImpact.Value(), r.Impact.Value(), r.Proceeds)
	}
}

func TestD33_InterpolationBetweenRealPointsUnderstatesVenueReport(t *testing.T) {
	// The measured Jupiter curve is convex; the lower-point rule must stay at or below
	// every straight line between neighbours.
	d := mustDepth(t, ports.ImpactSourceJupiterQuote, realCurves)
	c, err := impact.NewCurve(snapshot(t, d, tslaAsset(t), utc("2030-01-01T00:00:00Z")))
	if err != nil {
		t.Fatal(err)
	}
	for _, sale := range []int64{75000, 100000, 150000, 200000, 400000, 600000, 900000} {
		r, err := c.Evaluate(money(t, fmt.Sprint(sale)), impact.DefaultSweep()[1])
		if err != nil {
			t.Fatal(err)
		}
		var lo, hi goldenPoint
		pts := goldenCurves[ports.ImpactSourceJupiterQuote]["TSLA"].points
		for i := 0; i+1 < len(pts); i++ {
			if sale > pts[i].sale && sale < pts[i+1].sale {
				lo, hi = pts[i], pts[i+1]
			}
		}
		chord := lo.impact + (hi.impact-lo.impact)*(sale-lo.sale)/(hi.sale-lo.sale)
		if r.Impact.Value() > chord || r.Impact.Value() != lo.impact {
			t.Errorf("sale %d: impact %d, chord %d, want the lower point %d", sale, r.Impact.Value(), chord, lo.impact)
		}
	}
}
