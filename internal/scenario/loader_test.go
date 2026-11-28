package scenario_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/calendar/filecalendar"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/scenario"
)

func TestFR_BT_02_AllSevenScenarioFilesExist(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(repoRoot(), "testdata", "scenarios", "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, strings.TrimSuffix(filepath.Base(f), ".yaml"))
	}
	if !equalStrings(sortedCopy(got), sortedCopy(scenarioFiles)) {
		t.Fatalf("testdata/scenarios/*.yaml = %v, want exactly %v", got, scenarioFiles)
	}
}

func TestFR_BT_02_ScenarioFilesLoad(t *testing.T) {
	names := map[string]bool{}
	for _, f := range scenarioFiles {
		sc := loadScenario(t, f)
		if sc.Name == "" || names[sc.Name] {
			t.Errorf("%s: name %q is empty or repeated", f, sc.Name)
		}
		names[sc.Name] = true
		if sc.Description == "" {
			t.Errorf("%s: no description", f)
		}
		if !sc.Start.Before(sc.End) {
			t.Errorf("%s: start %s is not before end %s", f, sc.Start, sc.End)
		}
		if sc.Tick <= 0 || sc.Tick > time.Minute {
			t.Errorf("%s: tick %s, want a fixed cadence of at most one minute (the staleness limit is 60 s)", f, sc.Tick)
		}
		if sc.Start.Location() != time.UTC || sc.End.Location() != time.UTC {
			t.Errorf("%s: start and end must be UTC", f)
		}
		if sc.Path != scenarioPath(f) {
			t.Errorf("%s: Path = %q, want the loaded file %q", f, sc.Path, scenarioPath(f))
		}
	}
}

// FR-BT-02: assets, price paths (24/7 feed and official opens), positions,
// commitments and bids are all declarative inputs.
func TestFR_BT_02_ScenarioShape(t *testing.T) {
	var positions, commitments, bids, halts, stale, cures int
	for _, f := range scenarioFiles {
		sc := loadScenario(t, f)
		if len(sc.Assets) == 0 || len(sc.Providers) == 0 || len(sc.Venues) == 0 {
			t.Errorf("%s: needs assets, providers and venues", f)
		}
		for _, a := range sc.Assets {
			if len(sc.Prices[a.Symbol]) == 0 {
				t.Errorf("%s: asset %s has no 24/7 reference price path", f, a.Symbol)
			}
			if len(sc.Opens[a.Symbol]) == 0 {
				t.Errorf("%s: asset %s has no official open", f, a.Symbol)
			}
		}
		positions += len(sc.Positions)
		halts += len(sc.Halts)
		stale += len(sc.Stale)
		for _, a := range sc.Actions {
			switch a.Kind {
			case scenario.ActionPostCommitment:
				commitments++
			case scenario.ActionPlaceBid:
				bids++
			case scenario.ActionCure:
				cures++
			}
		}
	}
	for what, n := range map[string]int{"positions": positions, "commitments": commitments, "bids": bids, "halts": halts, "stale intervals": stale, "cures": cures} {
		if n == 0 {
			t.Errorf("no scenario declares %s", what)
		}
	}
}

// The scenarios use real calendar dates: the weekend ones run from the Friday
// 2026-02-06 close to the Monday 2026-02-09 open, the halt one on the trading
// Tuesday 2026-02-10, all of them trading days of the NYSE calendar.
func TestFR_BT_02_RealCalendarDates(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	cal, err := filecalendar.Load(filepath.Join(repoRoot(), "testdata", "calendars", "nyse.yaml"), ny)
	if err != nil {
		t.Fatal(err)
	}
	trading := func(day time.Time) (open, closeAt time.Time) {
		t.Helper()
		o, c, ok, err := cal.Session(context.Background(), day)
		if err != nil || !ok {
			t.Fatalf("%s is not a trading day of testdata/calendars/nyse.yaml (ok=%v err=%v)", day.Format("2006-01-02"), ok, err)
		}
		return o, c
	}
	friOpen, friClose := trading(at(t, "2026-02-06T15:00:00Z"))
	monOpen, _ := trading(at(t, "2026-02-09T15:00:00Z"))
	_, _ = trading(at(t, "2026-02-10T15:00:00Z"))
	if !friClose.Equal(at(t, "2026-02-06T21:00:00Z")) || !monOpen.Equal(at(t, "2026-02-09T14:30:00Z")) || friOpen.IsZero() {
		t.Fatalf("calendar sessions: Friday close %s, Monday open %s", friClose, monOpen)
	}
	for _, f := range scenarioFiles {
		sc := loadScenario(t, f)
		wantStart, wantEnd := "2026-02-06T15:00:00Z", "2026-02-09T15:00:00Z"
		if f == "06_trading_halt" {
			wantStart, wantEnd = "2026-02-10T13:00:00Z", "2026-02-10T22:00:00Z"
		}
		if f == "08_holiday_weekend" { // D-140: MLK weekend, Friday 2026-01-16 to Tuesday 2026-01-20
			wantStart, wantEnd = "2026-01-16T15:00:00Z", "2026-01-20T15:00:00Z"
		}
		expectTime(t, f+" start", sc.Start, wantStart)
		expectTime(t, f+" end", sc.End, wantEnd)
		if sc.Calendar != "testdata/calendars/nyse.yaml" {
			t.Errorf("%s: calendar = %q, want testdata/calendars/nyse.yaml", f, sc.Calendar)
		}
		for sym, opens := range sc.Opens {
			for _, o := range opens {
				day, err := time.Parse("2006-01-02", o.Session)
				if err != nil {
					t.Fatalf("%s: open session %q: %v", f, o.Session, err)
				}
				trading(day.Add(12 * time.Hour))
				_ = sym
			}
		}
	}
}

func TestFR_BT_02_ScenarioActionsAlignWithTheTick(t *testing.T) {
	for _, f := range scenarioFiles {
		sc := loadScenario(t, f)
		var prev time.Time
		for i, a := range sc.Actions {
			if a.At.Before(sc.Start) || a.At.After(sc.End) {
				t.Errorf("%s action %d (%s): at %s outside the run", f, i, a.Ref, a.At)
			}
			if a.At.Sub(sc.Start)%sc.Tick != 0 {
				t.Errorf("%s action %d (%s): at %s is not start plus whole ticks", f, i, a.Ref, a.At)
			}
			if a.At.Before(prev) {
				t.Errorf("%s action %d (%s): actions are not in ascending order", f, i, a.Ref)
			}
			prev = a.At
		}
	}
}

func TestFR_BT_02_LoadMissingFile(t *testing.T) {
	_, err := scenario.Load(filepath.Join(t.TempDir(), "nope.yaml"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Load(missing) error = %v, want fs.ErrNotExist", err)
	}
}

const minimalScenario = `name: tiny
description: one commitment and one bid
start: 2026-02-06T15:00:00Z
end: 2026-02-06T16:00:00Z
tick: 1m
calendar: testdata/calendars/nyse.yaml
assets:
  - {symbol: TSLAx, chain: base, address: "0x00000000000000000000000000000000000000a1"}
providers:
  - {id: prov-a, display_name: "Provider A", settlement_address: "0x00000000000000000000000000000000000000b1", deposit: "1000", api_key: key-prov-a}
venues:
  - {id: venue-1, api_key: key-venue-1}
prices:
  TSLAx:
    - {at: 2026-02-06T15:00:00Z, price: "100"}
stale:
  - {asset: TSLAx, from: 2026-02-06T15:10:00Z, to: 2026-02-06T15:20:00Z}
opens:
  TSLAx:
    - {session: 2026-02-09, price: "99"}
halts:
  - {asset: TSLAx, start: 2026-02-06T15:30:00Z, resumption: 2026-02-06T15:40:00Z}
positions:
  - {venue: venue-1, id: pos-1, asset: TSLAx, collateral: "10", debt: "500", lltv_bp: 8000}
actions:
  - {at: 2026-02-06T15:00:00Z, kind: post_commitment, ref: c-1, provider: prov-a, asset: TSLAx, quantity: "5", discount_bp: 300, fee_bp: 10, window_start: 2026-02-06T21:00:00Z, window_end: 2026-02-09T14:30:00Z}
  - {at: 2026-02-06T15:05:00Z, kind: submit_liquidation, ref: s-1, venue: venue-1, position: pos-1, asset: TSLAx, quantity: "5", max_discount_bp: 500, replay: true, credential: "provider:prov-a"}
  - {at: 2026-02-06T15:06:00Z, kind: cure, ref: cure-1, venue: venue-1, target: s-1}
  - {at: 2026-02-06T15:07:00Z, kind: place_bid, ref: b-1, provider: prov-a, asset: TSLAx, limit_price: "98.5", quantity: "1"}
`

func writeScenario(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "s.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFR_BT_02_LoadParsesEveryDeclaredField(t *testing.T) {
	sc, err := scenario.Load(writeScenario(t, minimalScenario))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	expectEq(t, "name", sc.Name, "tiny")
	expectEq(t, "tick", sc.Tick, time.Minute)
	expectTime(t, "start", sc.Start, "2026-02-06T15:00:00Z")
	expectTime(t, "end", sc.End, "2026-02-06T16:00:00Z")
	expectEq(t, "calendar", sc.Calendar, "testdata/calendars/nyse.yaml")
	if len(sc.Assets) != 1 || sc.Assets[0].Symbol != "TSLAx" || sc.Assets[0].Chain != "base" {
		t.Errorf("assets = %+v", sc.Assets)
	}
	if len(sc.Providers) != 1 || sc.Providers[0].Deposit != "1000" || sc.Providers[0].APIKey != "key-prov-a" || sc.Providers[0].DisplayName != "Provider A" {
		t.Errorf("providers = %+v", sc.Providers)
	}
	if len(sc.Venues) != 1 || sc.Venues[0].APIKey != "key-venue-1" {
		t.Errorf("venues = %+v", sc.Venues)
	}
	if p := sc.Prices["TSLAx"]; len(p) != 1 || p[0].Price != "100" {
		t.Errorf("prices = %+v", sc.Prices)
	}
	if len(sc.Stale) != 1 || sc.Stale[0].Asset != "TSLAx" {
		t.Errorf("stale = %+v", sc.Stale)
	}
	if o := sc.Opens["TSLAx"]; len(o) != 1 || o[0].Session != "2026-02-09" || o[0].Price != "99" {
		t.Errorf("opens = %+v", sc.Opens)
	}
	if len(sc.Halts) != 1 || sc.Halts[0].Start.IsZero() || sc.Halts[0].Resumption.IsZero() {
		t.Errorf("halts = %+v", sc.Halts)
	}
	if len(sc.Positions) != 1 || sc.Positions[0].LLTVBP != 8000 || sc.Positions[0].Collateral != "10" || sc.Positions[0].Debt != "500" {
		t.Errorf("positions = %+v", sc.Positions)
	}
	if len(sc.Actions) != 4 {
		t.Fatalf("actions = %d, want 4", len(sc.Actions))
	}
	c, s, cu, b := sc.Actions[0], sc.Actions[1], sc.Actions[2], sc.Actions[3]
	if c.Kind != scenario.ActionPostCommitment || c.DiscountBP != 300 || c.FeeBP != 10 || c.Quantity != "5" || c.WindowStart.IsZero() || c.WindowEnd.IsZero() || c.Provider != "prov-a" {
		t.Errorf("post_commitment = %+v", c)
	}
	if s.Kind != scenario.ActionSubmitLiquidation || s.MaxDiscountBP != 500 || !s.Replay || s.Credential != "provider:prov-a" || s.Position != "pos-1" || s.Venue != "venue-1" {
		t.Errorf("submit_liquidation = %+v", s)
	}
	if cu.Kind != scenario.ActionCure || cu.Target != "s-1" {
		t.Errorf("cure = %+v", cu)
	}
	if b.Kind != scenario.ActionPlaceBid || b.LimitPrice != "98.5" || b.Quantity != "1" {
		t.Errorf("place_bid = %+v", b)
	}
}

func TestFR_BT_02_LoadRejectsInvalidScenarios(t *testing.T) {
	cases := []struct {
		name     string
		old, new string
	}{
		{"unknown field", "tick: 1m\n", "tick: 1m\nbogus: 1\n"},
		{"end not after start", "end: 2026-02-06T16:00:00Z", "end: 2026-02-06T15:00:00Z"},
		{"zero tick", "tick: 1m", "tick: 0s"},
		{"negative tick", "tick: 1m", "tick: -1m"},
		{"action before start", "at: 2026-02-06T15:05:00Z, kind: submit", "at: 2026-02-06T14:55:00Z, kind: submit"},
		{"action after end", "at: 2026-02-06T15:05:00Z, kind: submit", "at: 2026-02-06T16:05:00Z, kind: submit"},
		{"action off the tick grid", "at: 2026-02-06T15:05:00Z, kind: submit", "at: 2026-02-06T15:05:30Z, kind: submit"},
		{"unknown action kind", "kind: submit_liquidation", "kind: explode"},
		{"unknown provider", "provider: prov-a, asset: TSLAx, quantity: \"5\"", "provider: prov-zz, asset: TSLAx, quantity: \"5\""},
		{"unknown venue", "venue: venue-1, position: pos-1, asset: TSLAx, quantity: \"5\"", "venue: venue-9, position: pos-1, asset: TSLAx, quantity: \"5\""},
		{"unknown asset in an action", "provider: prov-a, asset: TSLAx, quantity: \"5\"", "provider: prov-a, asset: NOPE, quantity: \"5\""},
		{"unknown position", "position: pos-1, asset: TSLAx, quantity: \"5\"", "position: pos-9, asset: TSLAx, quantity: \"5\""},
		{"duplicate action ref", "ref: cure-1", "ref: s-1"},
		{"cure of an unknown ref", "target: s-1", "target: ghost"},
		{"cure targets a bid", "target: s-1", "target: b-1"},
		{"cure targets a later action", "at: 2026-02-06T15:06:00Z, kind: cure, ref: cure-1, venue: venue-1, target: s-1", "at: 2026-02-06T15:04:00Z, kind: cure, ref: cure-1, venue: venue-1, target: s-1"},
		{"price path of an undeclared asset", "prices:\n  TSLAx:", "prices:\n  GHOST:"},
		{"non-positive price", "price: \"100\"", "price: \"0\""},
		{"malformed price", "price: \"100\"", "price: \"abc\""},
		{"stale interval reversed", "from: 2026-02-06T15:10:00Z, to: 2026-02-06T15:20:00Z", "from: 2026-02-06T15:20:00Z, to: 2026-02-06T15:10:00Z"},
		{"stale interval of an undeclared asset", "stale:\n  - {asset: TSLAx", "stale:\n  - {asset: GHOST"},
		{"halt of an undeclared asset", "halts:\n  - {asset: TSLAx", "halts:\n  - {asset: GHOST"},
		{"halt resuming before it starts", "start: 2026-02-06T15:30:00Z, resumption: 2026-02-06T15:40:00Z", "start: 2026-02-06T15:30:00Z, resumption: 2026-02-06T15:20:00Z"},
		{"duplicate provider id", "venues:", "  - {id: prov-a, display_name: \"Again\", settlement_address: \"0x00000000000000000000000000000000000000b3\", deposit: \"1\", api_key: key-2}\nvenues:"},
		{"malformed credential", "credential: \"provider:prov-a\"", "credential: \"root\""},
		{"credential of an undeclared provider", "credential: \"provider:prov-a\"", "credential: \"provider:ghost\""},
		{"position of an undeclared venue", "{venue: venue-1, id: pos-1", "{venue: venue-9, id: pos-1"},
		{"malformed document", "name: tiny", "name: [unclosed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(minimalScenario, tc.old) {
				t.Fatalf("test bug: %q not in the minimal scenario", tc.old)
			}
			content := strings.Replace(minimalScenario, tc.old, tc.new, 1)
			if tc.name == "duplicate provider id" {
				content = strings.Replace(minimalScenario, "venues:\n", tc.new+"\n", 1)
			}
			_, err := scenario.Load(writeScenario(t, content))
			if !errors.Is(err, shared.ErrInvalidValue) {
				t.Fatalf("Load error = %v, want shared.ErrInvalidValue", err)
			}
		})
	}
}
