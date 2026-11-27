package evm_test

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"pgregory.net/rapid"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/evm"
	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// D-12: USDC has 6 decimals and Money has 6, so the conversion is exact; the token has 18 and Quantity has 18.
func TestD12_USDCUnitsAreExactSixDecimals(t *testing.T) {
	defer unimpl(t)
	for _, c := range []struct{ in, want string }{{"0", "0"}, {"1", "1000000"}, {"1500.5", "1500500000"}, {"0.000001", "1"}, {"123456789.123456", "123456789123456"}} {
		got, err := evm.USDCUnits(money(t, c.in))
		noErr(t, err)
		wantBig(t, "USDCUnits("+c.in+")", got, c.want)
		back, err := evm.MoneyFromUSDC(got)
		noErr(t, err)
		if back.String() != money(t, c.in).String() {
			t.Fatalf("round trip of %s = %s", c.in, back)
		}
	}
}

func TestD12_USDCUnitsRejectsNegativeAndInvalidMoney(t *testing.T) {
	defer unimpl(t)
	neg, err := money(t, "1").Neg()
	noErr(t, err)
	_, err = evm.USDCUnits(neg)
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = evm.USDCUnits(shared.Money{})
	wantErr(t, err, shared.ErrInvalidValue)
}

func TestD12_MoneyFromUSDCRejectsNil(t *testing.T) {
	defer unimpl(t)
	_, err := evm.MoneyFromUSDC(nil)
	wantErr(t, err, shared.ErrInvalidValue)
}

func TestD12_StockUnitsAreExactEighteenDecimals(t *testing.T) {
	defer unimpl(t)
	for _, c := range []struct{ in, want string }{
		{"0", "0"}, {"1", "1000000000000000000"}, {"0.000000000000000001", "1"}, {"349.25", "349250000000000000000"},
	} {
		got, err := evm.StockUnits(qty(t, c.in))
		noErr(t, err)
		wantBig(t, "StockUnits("+c.in+")", got, c.want)
		back, err := evm.QuantityFromStock(got)
		noErr(t, err)
		if back.String() != qty(t, c.in).String() {
			t.Fatalf("round trip of %s = %s", c.in, back)
		}
	}
	_, err := evm.StockUnits(shared.Quantity{})
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = evm.QuantityFromStock(big.NewInt(-1))
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = evm.QuantityFromStock(nil)
	wantErr(t, err, shared.ErrInvalidValue)
}

// The oracle value is price micros times 1e18: 100 USDC per whole token is 1e26 (contracts/test/Fixture.sol PRICE).
func TestD12_OraclePriceIsMorphoScaled(t *testing.T) {
	defer unimpl(t)
	for _, c := range []struct{ in, want string }{
		{"100", "100000000000000000000000000"}, {"0.000001", "1000000000000000000"}, {"97.5", "97500000000000000000000000"},
	} {
		got, err := evm.OraclePrice(price(t, c.in))
		noErr(t, err)
		wantBig(t, "OraclePrice("+c.in+")", got, c.want)
	}
	_, err := evm.OraclePrice(shared.Price{})
	wantErr(t, err, shared.ErrInvalidValue)
}

func TestD12_PriceFromOracleRoundsAsTheModeSays(t *testing.T) {
	defer unimpl(t)
	exact := new(big.Int).Mul(big.NewInt(100_000_000), big.NewInt(1e18))
	half := new(big.Int).Add(exact, big.NewInt(5e17)) // 100.0000005
	for _, c := range []struct {
		name string
		v    *big.Int
		mode shared.RoundingMode
		want string
	}{
		{"exact down", exact, shared.RoundDown, "100"},
		{"exact up", exact, shared.RoundUp, "100"},
		{"fraction down", half, shared.RoundDown, "100"},
		{"fraction up", half, shared.RoundUp, "100.000001"},
		{"one wei up", new(big.Int).Add(exact, big.NewInt(1)), shared.RoundUp, "100.000001"},
		{"one wei down", new(big.Int).Add(exact, big.NewInt(1)), shared.RoundDown, "100"},
	} {
		got, err := evm.PriceFromOracle(c.v, c.mode)
		noErr(t, err)
		if got.String() != price(t, c.want).String() {
			t.Fatalf("%s: PriceFromOracle = %s, want %s", c.name, got, c.want)
		}
	}
}

func TestD12_PriceFromOracleRejectsZeroResultNilAndUnknownMode(t *testing.T) {
	defer unimpl(t)
	tiny := big.NewInt(999_999_999_999_999_999) // below one micro
	_, err := evm.PriceFromOracle(tiny, shared.RoundDown)
	wantErr(t, err, shared.ErrInvalidValue) // a price must be positive
	up, err := evm.PriceFromOracle(tiny, shared.RoundUp)
	noErr(t, err)
	if up.String() != price(t, "0.000001").String() {
		t.Fatalf("round up of a sub-micro price = %s", up)
	}
	_, err = evm.PriceFromOracle(nil, shared.RoundDown)
	wantErr(t, err, shared.ErrInvalidValue)
	_, err = evm.PriceFromOracle(big.NewInt(1e18), shared.RoundingMode(""))
	wantErr(t, err, shared.ErrInvalidValue) // no implicit default mode
}

func TestD12_OraclePriceRoundTripsForEveryPrice(t *testing.T) {
	defer unimpl(t)
	rapid.Check(t, func(t *rapid.T) {
		micros := rapid.Int64Range(1, 1_000_000_000_000_000).Draw(t, "micros")
		p, err := shared.NewPrice(big.NewInt(micros))
		if err != nil {
			t.Fatal(err)
		}
		v, err := evm.OraclePrice(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []shared.RoundingMode{shared.RoundDown, shared.RoundUp} {
			back, err := evm.PriceFromOracle(v, mode)
			if err != nil || !back.Equal(p) {
				t.Fatalf("round trip (%s) of %s = %v, %v", mode, p, back, err)
			}
		}
	})
}

func TestD22_BorrowerAddressOfAnAddressFormIDIsThatAddress(t *testing.T) {
	defer unimpl(t)
	want := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	for _, id := range []string{"0x00000000000000000000000000000000000000aa", "0x00000000000000000000000000000000000000AA"} {
		if got := evm.BorrowerAddress(shared.PositionID(id)); got != want {
			t.Fatalf("BorrowerAddress(%s) = %s, want %s", id, got, want)
		}
	}
	mixed := "0xAbCdEf0123456789aBcDeF0123456789AbCdEf01"
	if got := evm.BorrowerAddress(shared.PositionID(mixed)); got != common.HexToAddress(mixed) {
		t.Fatalf("mixed case address = %s", got)
	}
}

func TestD22_BorrowerAddressOfAnyOtherIDIsTheKeccakTail(t *testing.T) {
	defer unimpl(t)
	for _, id := range []string{"pos-1", "0xBB", "0x", "", "0x00000000000000000000000000000000000000aa00", "0xzz00000000000000000000000000000000000000"} {
		want := common.BytesToAddress(crypto.Keccak256([]byte(id)))
		if got := evm.BorrowerAddress(shared.PositionID(id)); got != want {
			t.Fatalf("BorrowerAddress(%q) = %s, want %s", id, got, want)
		}
	}
	if evm.BorrowerAddress("pos-1") == evm.BorrowerAddress("pos-2") {
		t.Fatal("two labels map to one address")
	}
}

func TestD22_PositionBytes32IsTheLeftPaddedBorrower(t *testing.T) {
	defer unimpl(t)
	got := evm.PositionBytes32(posA)
	var want [32]byte
	want[31] = 0xaa
	if got != want {
		t.Fatalf("PositionBytes32 = %x, want %x", got, want)
	}
	label := evm.PositionBytes32("pos-1")
	b := evm.BorrowerAddress("pos-1")
	if common.BytesToAddress(label[12:]) != b || new(big.Int).SetBytes(label[:12]).Sign() != 0 {
		t.Fatalf("PositionBytes32(label) = %x for borrower %s", label, b)
	}
}

func TestD23_FillIDHashIsKeccakOfTheFillID(t *testing.T) {
	defer unimpl(t)
	got := evm.FillIDHash("fill-1")
	if got != [32]byte(crypto.Keccak256Hash([]byte("fill-1"))) {
		t.Fatalf("FillIDHash = %x", got)
	}
	if evm.FillIDHash("fill-1") != got || evm.FillIDHash("fill-2") == got {
		t.Fatal("FillIDHash is not a deterministic injective map of the ID")
	}
}

func TestD24_LockRefIDIsScopedByPurposeAndDeterministic(t *testing.T) {
	defer unimpl(t)
	c, b := commitRef("x"), bidRef("x")
	want := [32]byte(crypto.Keccak256Hash([]byte(string(events.LockPurposeCommitment) + ":x")))
	if got := evm.LockRefID(c); got != want {
		t.Fatalf("LockRefID = %x, want keccak256(purpose:id) %x", got, want)
	}
	if evm.LockRefID(c) == evm.LockRefID(b) {
		t.Fatal("a commitment lock and a bid lock with one ID share an on-chain reference")
	}
	if evm.LockRefID(c) != evm.LockRefID(ports.LockRef{Purpose: events.LockPurposeCommitment, ID: "x"}) {
		t.Fatal("LockRefID is not deterministic")
	}
	if evm.LockRefID(commitRef("x")) == evm.LockRefID(commitRef("y")) {
		t.Fatal("two IDs share an on-chain reference")
	}
}
