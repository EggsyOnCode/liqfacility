package runner_test

import (
	"errors"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/backtest/runner"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func thresholds(t tb, primary, topUp int) runner.StressThresholds {
	t.Helper()
	th, err := runner.NewStressThresholds(primary, topUp)
	if err != nil {
		t.Fatalf("NewStressThresholds(%d, %d): %v", primary, topUp, err)
	}
	return th
}

// wk builds a weekend row with only the fields the classifier reads.
func wk(sym, fri string, gapPPM, ddPPM int64, hasPerp bool) runner.Weekend {
	w := runner.Weekend{Symbol: sym, FriDate: utc(fri), GapPPM: gapPPM, HasPerp: hasPerp}
	if hasPerp {
		w.DrawdownPPM = ddPPM
	}
	w.MonDate = w.FriDate.AddDate(0, 0, 3)
	return w
}

func TestD35_NewStressThresholds(t *testing.T) {
	th, err := runner.NewStressThresholds(500, 300)
	if err != nil || th.PrimaryBP() != 500 || th.TopUpBP() != 300 {
		t.Fatalf("got %v, %v", th, err)
	}
	if _, err := runner.NewStressThresholds(500, 500); err != nil {
		t.Errorf("equal thresholds must be accepted: %v", err)
	}
	if _, err := runner.NewStressThresholds(10000, 1); err != nil {
		t.Errorf("(10000, 1): %v", err)
	}
	for _, bad := range [][2]int{{300, 500}, {0, 0}, {500, 0}, {500, -1}, {-500, -600}, {10001, 300}} {
		if _, err := runner.NewStressThresholds(bad[0], bad[1]); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("(%d, %d) err = %v, want ErrInvalidValue", bad[0], bad[1], err)
		}
	}
}

func TestD35_EnumsAreValidated(t *testing.T) {
	for _, tier := range []runner.StressTier{runner.TierNone, runner.TierPrimary, runner.TierTopUp} {
		if !tier.IsValid() {
			t.Errorf("tier %q must be valid", tier)
		}
	}
	for _, c := range []runner.StressCriterion{runner.CriterionNone, runner.CriterionMondayGap, runner.CriterionPerpDrawdown, runner.CriterionGapAndPerpDD} {
		if !c.IsValid() {
			t.Errorf("criterion %q must be valid", c)
		}
	}
	if runner.StressTier("").IsValid() || runner.StressTier("secondary").IsValid() || runner.StressCriterion("").IsValid() || runner.StressCriterion("gap").IsValid() {
		t.Error("unknown values must be invalid")
	}
}

func TestD35_ClassifyTable(t *testing.T) {
	th := thresholds(t, 500, 300)
	const (
		gap   = runner.CriterionMondayGap
		dd    = runner.CriterionPerpDrawdown
		both  = runner.CriterionGapAndPerpDD
		prim  = runner.TierPrimary
		top   = runner.TierTopUp
		none  = runner.TierNone
		cnone = runner.CriterionNone
	)
	cases := []struct {
		name    string
		gap, dd int64
		perp    bool
		tier    runner.StressTier
		crit    runner.StressCriterion
	}{
		{"gap exactly 5% triggers", 50000, 0, true, prim, gap},
		{"negative gap exactly -5% triggers", -50000, 0, true, prim, gap},
		{"gap just under 5% is top-up", 49999, 0, true, top, gap},
		{"gap -4.9999% is top-up", -49999, 0, true, top, gap},
		{"gap exactly 3% is top-up", 30000, 0, true, top, gap},
		{"gap just under 3% is none", 29999, 0, true, none, cnone},
		{"drawdown exactly -5% triggers", 0, -50000, true, prim, dd},
		{"drawdown just above -5% is top-up", 0, -49999, true, top, dd},
		{"drawdown exactly -3% is top-up", 0, -30000, true, top, dd},
		{"drawdown just above -3% is none", 0, -29999, true, none, cnone},
		{"a perp RISE of 9% never counts as drawdown", 0, 90000, true, none, cnone},
		{"gap and drawdown both primary", 60000, -60000, true, prim, both},
		{"primary by gap only, drawdown only top-up: criterion of the tier", 60000, -35000, true, prim, gap},
		{"primary by drawdown only, gap only top-up", 35000, -55000, true, prim, dd},
		{"both at top-up", 35000, -35000, true, top, both},
		{"top-up by gap with a benign drawdown", 40000, -10000, true, top, gap},
		{"top-up by drawdown with a benign gap", 10000, -40000, true, top, dd},
		{"no perp: gap decides alone", 40000, 0, false, top, gap},
		{"no perp: primary gap", -70000, 0, false, prim, gap},
		{"no perp: nothing", 1000, 0, false, none, cnone},
		{"gap 33% (NVDA 2026-11-20 shape)", 330638, 1832, true, prim, gap},
	}
	for _, tc := range cases {
		w := wk("TSLA", "2026-11-20", tc.gap, tc.dd, tc.perp)
		got := runner.Classify(w, th)
		if got.Tier != tc.tier || got.Criterion != tc.crit {
			t.Errorf("%s: tier %s criterion %s, want %s / %s", tc.name, got.Tier, got.Criterion, tc.tier, tc.crit)
		}
	}
}

func TestD35_ClassifyIgnoresDrawdownWithoutPerp(t *testing.T) {
	w := wk("TSLA", "2025-09-12", 1000, 0, false)
	w.DrawdownPPM = -90000 // stray value: without a perp it must not be used
	if got := runner.Classify(w, thresholds(t, 500, 300)); got.Tier != runner.TierNone {
		t.Fatalf("tier = %s, want none", got.Tier)
	}
}

func TestD35_ClassificationRecordsInputs(t *testing.T) {
	w := wk("NVDA", "2026-11-06", -72734, -72546, true)
	c := runner.Classify(w, thresholds(t, 500, 300))
	if c.Symbol != "NVDA" || !c.FriDate.Equal(utc("2026-11-06")) || c.GapPPM != -72734 || c.DrawdownPPM != -72546 || !c.HasPerp {
		t.Errorf("classification = %+v", c)
	}
	if c.Tier != runner.TierPrimary || c.Criterion != runner.CriterionGapAndPerpDD {
		t.Errorf("tier %s criterion %s", c.Tier, c.Criterion)
	}
}

func TestD35_SeverityIsLargerOfGapAndDrawdown(t *testing.T) {
	th := thresholds(t, 500, 300)
	cases := []struct {
		gap, dd int64
		perp    bool
		want    int64
	}{
		{-72734, -72546, true, 72734},
		{10000, -47339, true, 47339},
		{-20000, 30000, true, 20000}, // a rise does not count
		{20000, -90000, false, 20000},
		{0, 0, true, 0},
	}
	for _, tc := range cases {
		if got := runner.Classify(wk("X", "2026-01-02", tc.gap, tc.dd, tc.perp), th).Severity(); got != tc.want {
			t.Errorf("gap %d dd %d perp %v: severity %d, want %d", tc.gap, tc.dd, tc.perp, got, tc.want)
		}
	}
}

func TestD35_DifferentThresholds(t *testing.T) {
	th := thresholds(t, 1000, 200)
	if got := runner.Classify(wk("X", "2026-01-02", 99999, 0, true), th); got.Tier != runner.TierTopUp {
		t.Errorf("9.9999%% with 10%% primary: tier %s", got.Tier)
	}
	if got := runner.Classify(wk("X", "2026-01-02", 100000, 0, true), th); got.Tier != runner.TierPrimary {
		t.Errorf("10%%: tier %s", got.Tier)
	}
	if got := runner.Classify(wk("X", "2026-01-02", 20000, 0, true), th); got.Tier != runner.TierTopUp {
		t.Errorf("2%% with 2%% top-up: tier %s", got.Tier)
	}
}

// Selection

func sel(t *testing.T, ws []runner.Weekend, min int) []runner.StressWeekend {
	t.Helper()
	out, err := runner.SelectStressWeekends(ws, runner.SelectionConfig{Thresholds: thresholds(t, 500, 300), MinWeekends: min})
	if err != nil {
		t.Fatalf("SelectStressWeekends(min %d): %v", min, err)
	}
	return out
}

func dates(ss []runner.StressWeekend) []string {
	var out []string
	for _, s := range ss {
		out = append(out, s.FriDate.Format("2006-01-02")+":"+string(s.Tier))
	}
	return out
}

func TestD35_SelectRealDataGivesThreePrimaryWeekends(t *testing.T) {
	got := sel(t, realWeekends(t), 3)
	want := []string{"2025-09-12:primary", "2026-11-06:primary", "2026-11-20:primary"}
	if !reflect.DeepEqual(dates(got), want) {
		t.Fatalf("selected %v, want %v (the benchmark's three weekends with a 5%% trigger)", dates(got), want)
	}
	byDate := map[string]runner.StressWeekend{}
	for _, s := range got {
		byDate[s.FriDate.Format("2006-01-02")] = s
	}

	s1 := byDate["2025-09-12"]
	if len(s1.Names) != 1 || s1.Names[0].Symbol != "TSLA" || s1.Names[0].Tier != runner.TierPrimary || s1.Names[0].Criterion != runner.CriterionMondayGap || s1.Names[0].HasPerp {
		t.Errorf("2025-09-12 names = %+v (TSLA gap +6.87%%, before the perp listing)", s1.Names)
	}
	if !s1.MonDate.Equal(utc("2025-09-15")) {
		t.Errorf("monday = %v", s1.MonDate)
	}

	s2 := byDate["2026-11-06"]
	if len(s2.Names) != 2 || s2.Names[0].Symbol != "META" || s2.Names[1].Symbol != "NVDA" {
		t.Fatalf("2026-11-06 names = %+v, want META then NVDA", s2.Names)
	}
	if s2.Names[0].Tier != runner.TierTopUp || s2.Names[0].Criterion != runner.CriterionMondayGap {
		t.Errorf("META = %+v, want top_up monday_gap (3.43%%)", s2.Names[0])
	}
	if s2.Names[1].Tier != runner.TierPrimary || s2.Names[1].Criterion != runner.CriterionGapAndPerpDD {
		t.Errorf("NVDA = %+v, want primary with both criteria (gap -7.27%%, drawdown -7.25%%)", s2.Names[1])
	}

	s3 := byDate["2026-11-20"]
	if len(s3.Names) != 3 || s3.Names[0].Symbol != "META" || s3.Names[1].Symbol != "NVDA" || s3.Names[2].Symbol != "TSLA" {
		t.Fatalf("2026-11-20 names = %+v", s3.Names)
	}
	for _, n := range s3.Names {
		if n.Tier != runner.TierPrimary || n.Criterion != runner.CriterionMondayGap {
			t.Errorf("%s = %+v, want primary monday_gap", n.Symbol, n)
		}
	}
}

func TestD35_SelectTopsUpOnlyAsNeededBySeverity(t *testing.T) {
	ws := realWeekends(t)
	got := sel(t, ws, 4)
	want := []string{"2025-09-12:primary", "2026-01-02:top_up", "2026-11-06:primary", "2026-11-20:primary"}
	if !reflect.DeepEqual(dates(got), want) {
		t.Fatalf("selected %v, want %v (META drawdown -4.73%% is the worst top-up)", dates(got), want)
	}
	n := got[1].Names
	if len(n) != 1 || n[0].Symbol != "META" || n[0].Criterion != runner.CriterionPerpDrawdown || n[0].Tier != runner.TierTopUp {
		t.Errorf("top-up names = %+v", n)
	}
	got5 := sel(t, ws, 5)
	want5 := []string{"2025-09-12:primary", "2026-01-02:top_up", "2026-11-06:primary", "2026-11-13:top_up", "2026-11-20:primary"}
	if !reflect.DeepEqual(dates(got5), want5) {
		t.Fatalf("selected %v, want %v (next worst: NVDA drawdown -4.45%%)", dates(got5), want5)
	}
	// Every stressed date: 3 primary + 10 top-up-only.
	if got13 := sel(t, ws, 13); len(got13) != 13 {
		t.Errorf("min 13 gave %d dates", len(got13))
	}
	if _, err := runner.SelectStressWeekends(ws, runner.SelectionConfig{Thresholds: thresholds(t, 500, 300), MinWeekends: 14}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("min 14 err = %v, want ErrNotFound", err)
	}
}

func TestD35_SelectKeepsAllPrimaryEvenAboveMinimum(t *testing.T) {
	if got := sel(t, realWeekends(t), 1); len(got) != 3 {
		t.Fatalf("min 1 selected %v, want all 3 primary dates", dates(got))
	}
}

func TestD35_SelectCountsDistinctDatesNotNames(t *testing.T) {
	ws := []runner.Weekend{
		wk("TSLA", "2026-11-20", 83613, 0, true),
		wk("NVDA", "2026-11-20", 330638, 0, true),
		wk("META", "2026-11-20", 55051, 0, true),
		wk("TSLA", "2026-11-06", 10000, -40000, true), // top-up
	}
	got := sel(t, ws, 2)
	if !reflect.DeepEqual(dates(got), []string{"2026-11-06:top_up", "2026-11-20:primary"}) {
		t.Fatalf("selected %v: three primary names on one date are one weekend, so one top-up is needed", dates(got))
	}
}

func TestD35_SelectDateTierAndNamesOrder(t *testing.T) {
	ws := []runner.Weekend{
		wk("TSLA", "2026-11-06", 40000, 0, true), // top-up name first in input order
		wk("NVDA", "2026-11-06", 60000, 0, true), // primary
		wk("META", "2026-11-06", 1000, 0, true),  // not stressed: excluded from Names
	}
	got := sel(t, ws, 1)
	if len(got) != 1 || got[0].Tier != runner.TierPrimary || len(got[0].Names) != 2 || got[0].Names[0].Symbol != "NVDA" || got[0].Names[1].Symbol != "TSLA" {
		t.Fatalf("got %+v", got)
	}
}

func TestD35_SelectTieBreaksByEarlierDate(t *testing.T) {
	ws := []runner.Weekend{
		wk("TSLA", "2026-03-20", 0, -40000, true),
		wk("NVDA", "2026-02-27", 0, -40000, true),
		wk("META", "2026-04-17", 0, -40000, true),
		wk("TSLA", "2026-11-20", 83613, 0, true),
	}
	got := sel(t, ws, 3)
	if !reflect.DeepEqual(dates(got), []string{"2026-02-27:top_up", "2026-03-20:top_up", "2026-11-20:primary"}) {
		t.Fatalf("selected %v: equal severity takes the earlier Friday first", dates(got))
	}
}

func TestD35_SelectIsOrderIndependentAndDoesNotMutateInput(t *testing.T) {
	ws := realWeekends(t)
	want := dates(sel(t, ws, 5))
	for seed := int64(1); seed <= 5; seed++ {
		shuffled := append([]runner.Weekend(nil), ws...)
		rand.New(rand.NewSource(seed)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		before := append([]runner.Weekend(nil), shuffled...)
		if got := dates(sel(t, shuffled, 5)); !reflect.DeepEqual(got, want) {
			t.Fatalf("seed %d: %v, want %v", seed, got, want)
		}
		for i := range before {
			if before[i].Symbol != shuffled[i].Symbol || !before[i].FriDate.Equal(shuffled[i].FriDate) {
				t.Fatalf("seed %d: input slice was reordered", seed)
			}
		}
	}
}

func TestD35_SelectErrors(t *testing.T) {
	cfg := runner.SelectionConfig{Thresholds: thresholds(t, 500, 300), MinWeekends: 0}
	if _, err := runner.SelectStressWeekends(realWeekends(t), cfg); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("min 0 err = %v, want ErrInvalidValue", err)
	}
	cfg.MinWeekends = -1
	if _, err := runner.SelectStressWeekends(realWeekends(t), cfg); !errors.Is(err, shared.ErrInvalidValue) {
		t.Errorf("min -1 err = %v, want ErrInvalidValue", err)
	}
	cfg.MinWeekends = 1
	if _, err := runner.SelectStressWeekends(nil, cfg); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("no weekends err = %v, want ErrNotFound", err)
	}
	calm := []runner.Weekend{wk("TSLA", "2026-11-20", 100, -100, true)}
	if _, err := runner.SelectStressWeekends(calm, cfg); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("no stressed weekend err = %v, want ErrNotFound", err)
	}
}

func TestD35_SelectedWeekendsRecordTheTriggeringCriterion(t *testing.T) {
	// FR-BL-09: the report states the criterion of every labelled weekend.
	for _, s := range sel(t, realWeekends(t), 13) {
		if !s.Tier.IsValid() || s.Tier == runner.TierNone || len(s.Names) == 0 {
			t.Errorf("%v: tier %s names %d", s.FriDate, s.Tier, len(s.Names))
		}
		for _, n := range s.Names {
			if n.Tier == runner.TierNone || !n.Criterion.IsValid() || n.Criterion == runner.CriterionNone {
				t.Errorf("%v %s: tier %s criterion %s", s.FriDate, n.Symbol, n.Tier, n.Criterion)
			}
		}
	}
}

func TestD35_StressWeekendDatesAreUTCMidnight(t *testing.T) {
	for _, s := range sel(t, realWeekends(t), 3) {
		if s.FriDate.Location() != time.UTC || s.FriDate.Hour() != 0 || s.MonDate.Before(s.FriDate) {
			t.Errorf("dates %v %v", s.FriDate, s.MonDate)
		}
	}
}
