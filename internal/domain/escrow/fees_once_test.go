package escrow

import (
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
)

// Verifier round 1 (D-L4-05): the fee is rounded UP once. 0.0000030001 x 1 = 3.0001 micro; x 3333 bp exact is
// 0.99993 micro -> 1 micro. Rounding the notional up first (4 micro) would give 1.3332 -> 2 micro.
func TestFR_COM_10_FeeIsRoundedUpOnceNotTwice(t *testing.T) {
	a := newAccount(t)
	e := one[events.FeeAccrued](t, mustEvs(t)(a.AccrueFee(feeSpec(t, "c-1", "0.0000030001", 3333, "1"), t1)))
	eqMoney(t, "Fee", e.Fee, "0.000001")
}
