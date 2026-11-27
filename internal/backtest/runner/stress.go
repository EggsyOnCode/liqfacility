package runner

import (
	"fmt"
	"sort"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// StressTier says which threshold a weekend crossed (D-35).
type StressTier string

// Stress tiers.
const (
	TierNone    StressTier = "none"
	TierPrimary StressTier = "primary"
	TierTopUp   StressTier = "top_up"
)

// IsValid reports whether t is a known tier.
func (t StressTier) IsValid() bool { return t == TierNone || t == TierPrimary || t == TierTopUp }

// StressCriterion records which criterion triggered (D-35, FR-BL-09).
type StressCriterion string

// Stress criteria.
const (
	CriterionNone         StressCriterion = "none"
	CriterionMondayGap    StressCriterion = "monday_gap"
	CriterionPerpDrawdown StressCriterion = "perp_drawdown"
	CriterionGapAndPerpDD StressCriterion = "monday_gap_and_perp_drawdown"
)

// IsValid reports whether c is a known criterion.
func (c StressCriterion) IsValid() bool {
	switch c {
	case CriterionNone, CriterionMondayGap, CriterionPerpDrawdown, CriterionGapAndPerpDD:
		return true
	}
	return false
}

// StressThresholds are the D-35 thresholds in basis points.
type StressThresholds struct{ primaryBP, topUpBP int }

// NewStressThresholds requires 0 < topUp <= primary <= 10000, else ErrInvalidValue.
func NewStressThresholds(primaryBP, topUpBP int) (StressThresholds, error) {
	if topUpBP <= 0 || topUpBP > primaryBP || primaryBP > 10_000 {
		return StressThresholds{}, invalid("stress thresholds need 0 < top-up (%d) <= primary (%d) <= 10000", topUpBP, primaryBP)
	}
	return StressThresholds{primaryBP: primaryBP, topUpBP: topUpBP}, nil
}

// PrimaryBP returns the primary threshold (default 500).
func (t StressThresholds) PrimaryBP() int { return t.primaryBP }

// TopUpBP returns the top-up threshold (default 300).
func (t StressThresholds) TopUpBP() int { return t.topUpBP }

// Classification is the D-35 label of one (symbol, weekend).
type Classification struct {
	Symbol      string
	FriDate     time.Time
	Tier        StressTier
	Criterion   StressCriterion
	GapPPM      int64
	DrawdownPPM int64
	HasPerp     bool
}

// Severity is max(-GapPPM, -DrawdownPPM when HasPerp), floored at zero: only
// downside moves count (D-99). It is the key used to rank top-ups.
func (c Classification) Severity() int64 {
	sev := int64(0)
	if c.GapPPM < 0 {
		sev = -c.GapPPM
	}
	if c.HasPerp && -c.DrawdownPPM > sev {
		sev = -c.DrawdownPPM
	}
	return sev
}

// crossing reports which criteria reach thresholdBP.
func crossing(w Weekend, thresholdBP int) (gap, drawdown bool) {
	limit := int64(thresholdBP) * 100
	return w.GapPPM <= -limit, w.HasPerp && w.DrawdownPPM <= -limit
}

func criterionOf(gap, drawdown bool) StressCriterion {
	switch {
	case gap && drawdown:
		return CriterionGapAndPerpDD
	case gap:
		return CriterionMondayGap
	case drawdown:
		return CriterionPerpDrawdown
	}
	return CriterionNone
}

// Classify applies D-35. A criterion crosses threshold T bp when
// GapPPM <= -T*100 (a Monday gap down) or, only when HasPerp,
// DrawdownPPM <= -T*100 (worst perp drawdown from the Friday close). Upside
// moves never count (D-99, downside-only stress). Tier is primary when any criterion crosses the primary
// threshold, else top_up when any crosses the top-up threshold, else none.
// Criterion names the criteria that crossed the threshold OF THE ASSIGNED TIER
// (both when both did); CriterionNone for TierNone. Equality triggers.
func Classify(w Weekend, t StressThresholds) Classification {
	c := Classification{Symbol: w.Symbol, FriDate: w.FriDate, Tier: TierNone, Criterion: CriterionNone,
		GapPPM: w.GapPPM, DrawdownPPM: w.DrawdownPPM, HasPerp: w.HasPerp}
	if gap, dd := crossing(w, t.primaryBP); gap || dd {
		c.Tier, c.Criterion = TierPrimary, criterionOf(gap, dd)
	} else if gap, dd := crossing(w, t.topUpBP); gap || dd {
		c.Tier, c.Criterion = TierTopUp, criterionOf(gap, dd)
	}
	return c
}

// StressWeekend is one stressed Friday date with the names that crossed.
type StressWeekend struct {
	FriDate time.Time
	MonDate time.Time
	// Tier is TierPrimary when any name is primary, else TierTopUp.
	Tier StressTier
	// Names are the classifications with Tier != none on this date, ordered by symbol.
	Names []Classification
}

// severity is the largest Severity over the date's names.
func (s StressWeekend) severity() int64 {
	var max int64
	for _, n := range s.Names {
		if v := n.Severity(); v > max {
			max = v
		}
	}
	return max
}

// SelectionConfig drives SelectStressWeekends.
type SelectionConfig struct {
	Thresholds StressThresholds
	// MinWeekends is the number of distinct stressed Friday dates required (3 per the SRS).
	MinWeekends int
}

// SelectStressWeekends returns the stressed dates: every date with a primary
// name, plus, only when fewer than MinWeekends primary dates exist, the
// highest-severity top-up-only dates (severity = max Severity over the date's
// names; ties by earlier FriDate) until MinWeekends is reached. The result is
// ordered by FriDate ascending. MinWeekends < 1 is ErrInvalidValue; fewer than
// MinWeekends available even with top-ups is ErrNotFound. Deterministic.
func SelectStressWeekends(weekends []Weekend, cfg SelectionConfig) ([]StressWeekend, error) {
	if cfg.MinWeekends < 1 {
		return nil, invalid("MinWeekends %d below 1", cfg.MinWeekends)
	}
	var primary, topUp []StressWeekend
	for _, s := range groupStressed(weekends, cfg.Thresholds) {
		if s.Tier == TierPrimary {
			primary = append(primary, s)
		} else {
			topUp = append(topUp, s)
		}
	}
	sort.SliceStable(topUp, func(i, j int) bool {
		if a, b := topUp[i].severity(), topUp[j].severity(); a != b {
			return a > b
		}
		return topUp[i].FriDate.Before(topUp[j].FriDate)
	})
	picked := primary
	need := cfg.MinWeekends - len(primary)
	if need > len(topUp) {
		return nil, fmt.Errorf("%w: %d stressed weekends available, %d required", shared.ErrNotFound, len(primary)+len(topUp), cfg.MinWeekends)
	}
	if need > 0 {
		picked = append(picked, topUp[:need]...)
	}
	sort.Slice(picked, func(i, j int) bool { return picked[i].FriDate.Before(picked[j].FriDate) })
	return picked, nil
}

// groupStressed classifies every row and groups the stressed ones by Friday.
func groupStressed(weekends []Weekend, t StressThresholds) []StressWeekend {
	byDate := map[int64]*StressWeekend{}
	for _, w := range weekends {
		c := Classify(w, t)
		if c.Tier == TierNone {
			continue
		}
		s, ok := byDate[w.FriDate.Unix()]
		if !ok {
			s = &StressWeekend{FriDate: w.FriDate, MonDate: w.MonDate, Tier: TierTopUp}
			byDate[w.FriDate.Unix()] = s
		}
		if w.MonDate.Before(s.MonDate) {
			s.MonDate = w.MonDate
		}
		if c.Tier == TierPrimary {
			s.Tier = TierPrimary
		}
		s.Names = append(s.Names, c)
	}
	out := make([]StressWeekend, 0, len(byDate))
	for _, s := range byDate {
		sort.Slice(s.Names, func(i, j int) bool { return s.Names[i].Symbol < s.Names[j].Symbol })
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FriDate.Before(out[j].FriDate) })
	return out
}
