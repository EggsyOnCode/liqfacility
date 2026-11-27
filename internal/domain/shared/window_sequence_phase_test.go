package shared_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

var t0 = time.Date(2026, 3, 6, 21, 0, 0, 0, time.UTC)

const maxWin = 72 * time.Hour

func TestValueObjects_CapacityWindow_Table(t *testing.T) {
	cases := []struct {
		name    string
		start   time.Time
		end     time.Time
		max     time.Duration
		wantErr bool
	}{
		{"1h ok", t0, t0.Add(time.Hour), maxWin, false},
		{"exactly max ok", t0, t0.Add(maxWin), maxWin, false},
		{"1ns over max", t0, t0.Add(maxWin + time.Nanosecond), maxWin, true},
		{"1ns window ok", t0, t0.Add(time.Nanosecond), maxWin, false},
		{"start == end", t0, t0, maxWin, true},
		{"start after end", t0, t0.Add(-time.Hour), maxWin, true},
		{"zero max", t0, t0.Add(time.Hour), 0, true},
		{"negative max", t0, t0.Add(time.Hour), -time.Hour, true},
		{"custom max 1h exceeded", t0, t0.Add(2 * time.Hour), time.Hour, true},
		{"custom max 200h ok", t0, t0.Add(200 * time.Hour), 200 * time.Hour, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w, err := shared.NewCapacityWindow(c.start, c.end, c.max)
			if c.wantErr {
				if !errors.Is(err, shared.ErrInvalidValue) {
					t.Fatalf("err = %v, want ErrInvalidValue", err)
				}
				if w.IsValid() {
					t.Fatal("must be invalid on error")
				}
				return
			}
			if err != nil || !w.IsValid() {
				t.Fatalf("err = %v", err)
			}
			if !w.Start().Equal(c.start) || !w.End().Equal(c.end) || w.Duration() != c.end.Sub(c.start) {
				t.Fatalf("accessors wrong: %v %v %v", w.Start(), w.End(), w.Duration())
			}
		})
	}
}

func TestValueObjects_CapacityWindow_ZeroValueInvalid(t *testing.T) {
	var w shared.CapacityWindow
	if w.IsValid() {
		t.Fatal("zero CapacityWindow must be invalid")
	}
}

func TestValueObjects_CapacityWindow_Equality(t *testing.T) {
	a, _ := shared.NewCapacityWindow(t0, t0.Add(time.Hour), maxWin)
	b, _ := shared.NewCapacityWindow(t0, t0.Add(time.Hour), maxWin)
	c, _ := shared.NewCapacityWindow(t0, t0.Add(2*time.Hour), maxWin)
	loc := time.FixedZone("X", 5*3600)
	d, _ := shared.NewCapacityWindow(t0.In(loc), t0.Add(time.Hour).In(loc), maxWin)
	if !a.Equal(b) || a.Equal(c) {
		t.Fatal("equality broken")
	}
	if !a.Equal(d) {
		t.Fatal("same instants in different zones must be Equal (compare with time.Equal)")
	}
	// maxLength is a validation parameter, not part of identity.
	e, _ := shared.NewCapacityWindow(t0, t0.Add(time.Hour), 100*time.Hour)
	if !a.Equal(e) {
		t.Fatal("max length must not affect equality")
	}
}

func TestValueObjects_Property_CapacityWindow(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		startOff := rapid.Int64Range(0, 1<<40).Draw(t, "so")
		lenNs := rapid.Int64Range(-int64(200*time.Hour), int64(200*time.Hour)).Draw(t, "len")
		max := time.Duration(rapid.Int64Range(1, int64(100*time.Hour)).Draw(t, "max"))
		start := t0.Add(time.Duration(startOff))
		end := start.Add(time.Duration(lenNs))
		w, err := shared.NewCapacityWindow(start, end, max)
		valid := lenNs > 0 && time.Duration(lenNs) <= max
		if valid != (err == nil) {
			t.Fatalf("len %d max %d: err = %v", lenNs, max, err)
		}
		if err == nil && (!w.Start().Before(w.End()) || w.Duration() > max) {
			t.Fatal("invariant start<end, duration<=max violated")
		}
		if err != nil && !errors.Is(err, shared.ErrInvalidValue) {
			t.Fatalf("wrong sentinel %v", err)
		}
	})
}

// ---- Sequence ----

func TestValueObjects_Sequence(t *testing.T) {
	if _, err := shared.NewSequence(0); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("NewSequence(0) err = %v, want ErrInvalidValue", err)
	}
	var z shared.Sequence
	if z.IsValid() {
		t.Fatal("zero Sequence must be invalid")
	}
	if _, err := z.Next(); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("zero.Next err = %v", err)
	}
	s, err := shared.NewSequence(1)
	if err != nil || s.Value() != 1 || !s.IsValid() {
		t.Fatalf("NewSequence(1): %v", err)
	}
	n, err := s.Next()
	if err != nil || n.Value() != 2 {
		t.Fatalf("Next: %v %v", n.Value(), err)
	}
	if s.Value() != 1 {
		t.Fatal("Next mutated receiver")
	}
	if s.Cmp(n) >= 0 || n.Cmp(s) <= 0 || s.Cmp(s) != 0 {
		t.Fatal("Cmp")
	}
	if !s.Equal(mustSeq(t, 1)) || s.Equal(n) {
		t.Fatal("Equal")
	}
}

func mustSeq(t tb, v uint64) shared.Sequence {
	t.Helper()
	s, err := shared.NewSequence(v)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return s
}

func TestNFR_03_Sequence_OverflowRefused(t *testing.T) {
	last := mustSeq(t, math.MaxUint64-1)
	n, err := last.Next()
	if err != nil || n.Value() != math.MaxUint64 {
		t.Fatalf("Next to max: %v %v", n.Value(), err)
	}
	if w, err := n.Next(); !errors.Is(err, shared.ErrInvalidValue) || w.IsValid() {
		t.Fatalf("Next at MaxUint64 must fail (no wraparound), got %d err %v", w.Value(), err)
	}
}

func TestValueObjects_Property_Sequence_StrictlyMonotonic(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		v := rapid.Uint64Range(1, math.MaxUint64-1).Draw(t, "v")
		s := mustSeq(t, v)
		n, err := s.Next()
		if err != nil {
			t.Fatal(err)
		}
		if n.Value() != v+1 || s.Cmp(n) != -1 {
			t.Fatal("not strictly monotonic by 1")
		}
	})
}

// ---- MarketPhase ----

func TestValueObjects_MarketPhase(t *testing.T) {
	valid := []shared.MarketPhase{shared.MarketPhaseOpen, shared.MarketPhaseClosed, shared.MarketPhaseReopening}
	seen := map[string]bool{}
	for _, p := range valid {
		if !p.IsValid() {
			t.Errorf("%q must be valid", string(p))
		}
		if seen[p.String()] {
			t.Errorf("duplicate string %q", p.String())
		}
		seen[p.String()] = true
		got, err := shared.ParseMarketPhase(p.String())
		if err != nil || got != p {
			t.Errorf("round trip %q: %q %v", p.String(), got, err)
		}
	}
	var zero shared.MarketPhase
	if zero.IsValid() {
		t.Error("zero MarketPhase must be invalid")
	}
	for _, s := range []string{"", "OPEN", "halted", "reopen", " open"} {
		if _, err := shared.ParseMarketPhase(s); !errors.Is(err, shared.ErrInvalidValue) {
			t.Errorf("ParseMarketPhase(%q) err = %v, want ErrInvalidValue", s, err)
		}
		if shared.MarketPhase(s).IsValid() {
			t.Errorf("MarketPhase(%q) must not be valid", s)
		}
	}
}

// ---- AssetID ----

func TestValueObjects_AssetID(t *testing.T) {
	const addr = "0x1111111111111111111111111111111111111111"
	a, err := shared.NewAssetID("TSLAx", "base", addr)
	if err != nil || !a.IsValid() {
		t.Fatalf("NewAssetID: %v", err)
	}
	if a.Symbol() != "TSLAx" || a.Chain() != "base" || a.Address() != addr {
		t.Fatal("accessors")
	}
	b, _ := shared.NewAssetID("TSLAx", "base", addr)
	if !a.Equal(b) || !b.Equal(a) {
		t.Fatal("equal on all three fields")
	}
	for name, o := range map[string]struct{ s, c, a string }{
		"symbol":  {"AAPLx", "base", addr},
		"chain":   {"TSLAx", "ethereum", addr},
		"address": {"TSLAx", "base", "0x2222222222222222222222222222222222222222"},
	} {
		x, err := shared.NewAssetID(o.s, o.c, o.a)
		if err != nil {
			t.Fatal(err)
		}
		if a.Equal(x) {
			t.Errorf("differs in %s but Equal", name)
		}
	}
	for name, o := range map[string]struct{ s, c, a string }{
		"empty symbol":  {"", "base", addr},
		"empty chain":   {"TSLAx", "", addr},
		"empty address": {"TSLAx", "base", ""},
		"all empty":     {"", "", ""},
	} {
		x, err := shared.NewAssetID(o.s, o.c, o.a)
		if !errors.Is(err, shared.ErrInvalidValue) || x.IsValid() {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	var z shared.AssetID
	if z.IsValid() {
		t.Fatal("zero AssetID must be invalid")
	}
	if a.String() == "" {
		t.Fatal("String must be non-empty")
	}
}

func TestValueObjects_AssetID_UsableAsMapKey(t *testing.T) {
	a, _ := shared.NewAssetID("TSLAx", "base", "0xabc")
	b, _ := shared.NewAssetID("TSLAx", "base", "0xabc")
	m := map[shared.AssetID]int{a: 1}
	m[b]++
	if len(m) != 1 || m[a] != 2 {
		t.Fatal("AssetID must be comparable by value (==) so it can key maps")
	}
}
