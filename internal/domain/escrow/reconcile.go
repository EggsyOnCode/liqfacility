package escrow

import (
	"fmt"
	"sort"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Reconcile compares the ledger balances with the settlement balances (FR-ESC-04, D-24, D-58) and returns every
// break ascending by provider ID then field ("locked" before "total"); nil when the layers agree. It never
// changes either side and never fixes anything (D-L4-04).
func Reconcile(ledger, settlement map[shared.ProviderID]Balances) ([]Break, error) {
	ids := make([]shared.ProviderID, 0, len(ledger))
	for id := range ledger {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var out []Break
	for _, id := range ids {
		l := ledger[id]
		s, ok := settlement[id]
		if !ok {
			s = Balances{Total: shared.ZeroMoney(), Locked: shared.ZeroMoney()}
		}
		if !l.Total.IsValid() || !l.Locked.IsValid() || !s.Total.IsValid() || !s.Locked.IsValid() {
			return nil, fmt.Errorf("%w: invalid balance for provider %s", shared.ErrInvalidValue, id)
		}
		for _, p := range []struct {
			f      BreakField
			lv, sv shared.Money
		}{{BreakFieldLocked, l.Locked, s.Locked}, {BreakFieldTotal, l.Total, s.Total}} {
			if p.lv.Equal(p.sv) {
				continue
			}
			out = append(out, Break{ProviderID: id, Field: p.f, Ledger: p.lv, Settlement: p.sv, Difference: sub(p.lv, p.sv)})
		}
	}
	return out, nil
}
