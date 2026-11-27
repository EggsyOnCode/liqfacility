package scenario

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: scenario: %s", shared.ErrInvalidValue, fmt.Sprintf(format, args...))
}

// Load reads and validates a scenario file. A file that cannot be read wraps
// the underlying error (fs.ErrNotExist for a missing file). Invalid content
// wraps shared.ErrInvalidValue: malformed YAML; unknown YAML fields; End not
// after Start; Tick not positive; an action instant outside [Start, End] or not
// Start plus a whole number of Ticks, or actions not in ascending instant order;
// an unknown action kind; a provider, venue, asset or position that an action,
// position, stale interval, halt or price path names without declaring it; a
// duplicate action Ref or provider, venue or position id; a Target that is not
// the Ref of an earlier action of the matching kind; a non-positive or malformed
// price, or a price path that is not ascending by instant; a stale interval or
// halt that is empty or ends before it starts; a credential that is not
// "provider:<id>", "venue:<id>" or "none", or names an undeclared principal.
// Official opens may lie outside [Start, End].
func Load(path string) (*Scenario, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("scenario: %w", err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	sc := &Scenario{}
	if err := dec.Decode(sc); err != nil && !errors.Is(err, io.EOF) {
		return nil, invalid("%s: %v", path, err)
	}
	sc.Path = path
	sc.normalise()
	if err := sc.validate(); err != nil {
		return nil, fmt.Errorf("%w (%s)", err, path)
	}
	return sc, nil
}

// normalise puts every instant in UTC.
func (sc *Scenario) normalise() {
	sc.Start, sc.End = sc.Start.UTC(), sc.End.UTC()
	for sym, pts := range sc.Prices {
		for i := range pts {
			sc.Prices[sym][i].At = pts[i].At.UTC()
		}
	}
	for i := range sc.Stale {
		sc.Stale[i].From, sc.Stale[i].To = sc.Stale[i].From.UTC(), sc.Stale[i].To.UTC()
	}
	for i := range sc.Halts {
		sc.Halts[i].Start, sc.Halts[i].Resumption = sc.Halts[i].Start.UTC(), sc.Halts[i].Resumption.UTC()
	}
	for i := range sc.Actions {
		a := &sc.Actions[i]
		a.At, a.WindowStart, a.WindowEnd, a.EligibleAt = a.At.UTC(), a.WindowStart.UTC(), a.WindowEnd.UTC(), a.EligibleAt.UTC()
	}
}

// ids are the declared names of a scenario.
type ids struct {
	assets, providers, venues, positions map[string]bool
}

func (sc *Scenario) validate() error {
	if sc.Name == "" {
		return invalid("name is empty")
	}
	if !sc.End.After(sc.Start) {
		return invalid("end %s is not after start %s", sc.End, sc.Start)
	}
	if sc.Tick <= 0 {
		return invalid("tick must be positive")
	}
	d, err := sc.declared()
	if err != nil {
		return err
	}
	for _, check := range []func(*ids) error{sc.checkPrices, sc.checkFeedEvents, sc.checkPositions, sc.checkActions} {
		if err := check(d); err != nil {
			return err
		}
	}
	return nil
}

// declared collects the declared ids and rejects duplicates and bad values.
func (sc *Scenario) declared() (*ids, error) {
	d := &ids{assets: map[string]bool{}, providers: map[string]bool{}, venues: map[string]bool{}, positions: map[string]bool{}}
	for _, a := range sc.Assets {
		if _, err := shared.NewAssetID(a.Symbol, a.Chain, a.Address); err != nil {
			return nil, invalid("asset %q: %v", a.Symbol, err)
		}
		if d.assets[a.Symbol] {
			return nil, invalid("duplicate asset %q", a.Symbol)
		}
		d.assets[a.Symbol] = true
	}
	for _, p := range sc.Providers {
		if p.ID == "" || d.providers[p.ID] {
			return nil, invalid("provider id %q is empty or duplicated", p.ID)
		}
		if _, err := shared.ParseMoney(p.Deposit); err != nil {
			return nil, invalid("provider %s deposit: %v", p.ID, err)
		}
		d.providers[p.ID] = true
	}
	for _, v := range sc.Venues {
		if v.ID == "" || d.venues[v.ID] {
			return nil, invalid("venue id %q is empty or duplicated", v.ID)
		}
		d.venues[v.ID] = true
	}
	return d, nil
}

func (sc *Scenario) checkPrices(d *ids) error {
	for sym, pts := range sc.Prices {
		if !d.assets[sym] {
			return invalid("price path of undeclared asset %q", sym)
		}
		for i, p := range pts {
			if _, err := shared.ParsePrice(p.Price); err != nil {
				return invalid("price %q of %s: %v", p.Price, sym, err)
			}
			if i > 0 && !p.At.After(pts[i-1].At) {
				return invalid("price path of %s is not ascending at %s", sym, p.At)
			}
		}
	}
	for sym, opens := range sc.Opens {
		if !d.assets[sym] {
			return invalid("open prices of undeclared asset %q", sym)
		}
		for _, o := range opens {
			if _, err := time.Parse("2006-01-02", o.Session); err != nil {
				return invalid("open session %q of %s: %v", o.Session, sym, err)
			}
			if _, err := shared.ParsePrice(o.Price); err != nil {
				return invalid("open price %q of %s: %v", o.Price, sym, err)
			}
		}
	}
	return nil
}

func (sc *Scenario) checkFeedEvents(d *ids) error {
	for _, s := range sc.Stale {
		if !d.assets[s.Asset] {
			return invalid("stale interval of undeclared asset %q", s.Asset)
		}
		if !s.To.After(s.From) {
			return invalid("stale interval of %s is empty or reversed", s.Asset)
		}
	}
	for _, h := range sc.Halts {
		if !d.assets[h.Asset] {
			return invalid("halt of undeclared asset %q", h.Asset)
		}
		if !h.Resumption.IsZero() && !h.Resumption.After(h.Start) {
			return invalid("halt of %s resumes before it starts", h.Asset)
		}
	}
	return nil
}

func (sc *Scenario) checkPositions(d *ids) error {
	for _, p := range sc.Positions {
		if p.ID == "" || d.positions[p.ID] {
			return invalid("position id %q is empty or duplicated", p.ID)
		}
		if !d.venues[p.Venue] || !d.assets[p.Asset] {
			return invalid("position %s names an undeclared venue or asset", p.ID)
		}
		d.positions[p.ID] = true
	}
	return nil
}

var kindOfTarget = map[ActionKind]ActionKind{
	ActionCure: ActionSubmitLiquidation, ActionCancelLiquidation: ActionSubmitLiquidation,
	ActionCancelCommitment: ActionPostCommitment,
}

var knownKinds = map[ActionKind]bool{
	ActionPostCommitment: true, ActionCancelCommitment: true, ActionSubmitLiquidation: true, ActionCure: true,
	ActionCancelLiquidation: true, ActionPlaceBid: true, ActionDeposit: true, ActionWithdraw: true,
}

func (sc *Scenario) checkActions(d *ids) error {
	kinds := map[string]ActionKind{}
	var prev time.Time
	for i, a := range sc.Actions {
		if !knownKinds[a.Kind] {
			return invalid("action %d: unknown kind %q", i, a.Kind)
		}
		if a.At.Before(sc.Start) || a.At.After(sc.End) || a.At.Sub(sc.Start)%sc.Tick != 0 {
			return invalid("action %d (%s): instant %s is outside the run or off the tick grid", i, a.Ref, a.At)
		}
		if a.At.Before(prev) {
			return invalid("action %d (%s): actions are not in ascending order", i, a.Ref)
		}
		prev = a.At
		if a.Ref == "" || kinds[a.Ref] != "" {
			return invalid("action %d: ref %q is empty or duplicated", i, a.Ref)
		}
		if err := checkNames(d, a); err != nil {
			return err
		}
		if want, ok := kindOfTarget[a.Kind]; ok && kinds[a.Target] != want {
			return invalid("action %s: target %q is not an earlier %s", a.Ref, a.Target, want)
		}
		if err := checkCredential(d, a.Credential); err != nil {
			return err
		}
		kinds[a.Ref] = a.Kind
	}
	return nil
}

func checkNames(d *ids, a Action) error {
	for _, n := range []struct {
		what, name string
		set        map[string]bool
	}{{"provider", a.Provider, d.providers}, {"venue", a.Venue, d.venues}, {"asset", a.Asset, d.assets}, {"position", a.Position, d.positions}} {
		if n.name != "" && !n.set[n.name] {
			return invalid("action %s names undeclared %s %q", a.Ref, n.what, n.name)
		}
	}
	return nil
}

func checkCredential(d *ids, c string) error {
	if c == "" || c == "none" {
		return nil
	}
	kind, id, ok := strings.Cut(c, ":")
	switch {
	case ok && kind == "provider" && d.providers[id], ok && kind == "venue" && d.venues[id]:
		return nil
	}
	return invalid("credential %q is not none, provider:<id> or venue:<id> of a declared principal", c)
}
