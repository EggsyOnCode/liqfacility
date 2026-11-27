package impact

import (
	"fmt"
	"math/big"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Level is one order-book level.
type Level struct {
	Price  shared.Price
	Volume shared.Quantity
}

// Book is an immutable order-book snapshot.
type Book struct {
	capturedAt time.Time
	bids, asks []Level
}

// NewBook validates and copies the levels. Bids must be non-empty and strictly
// descending in price, asks strictly ascending (may be empty), every price
// valid and every volume positive, and the best bid below the best ask when
// asks exist; otherwise ErrInvalidValue.
func NewBook(capturedAt time.Time, bids, asks []Level) (Book, error) {
	if len(bids) == 0 {
		return Book{}, fmt.Errorf("%w: book has no bids", shared.ErrInvalidValue)
	}
	if err := checkSide(bids, -1); err != nil {
		return Book{}, err
	}
	if err := checkSide(asks, 1); err != nil {
		return Book{}, err
	}
	if len(asks) > 0 && bids[0].Price.Cmp(asks[0].Price) >= 0 {
		return Book{}, fmt.Errorf("%w: book is crossed", shared.ErrInvalidValue)
	}
	return Book{capturedAt: capturedAt.UTC(), bids: copyLevels(bids), asks: copyLevels(asks)}, nil
}

// checkSide verifies levels are valid and strictly ordered: dir -1 descending, +1 ascending.
func checkSide(levels []Level, dir int) error {
	for i, l := range levels {
		if !l.Price.IsValid() || !l.Volume.IsValid() || l.Volume.IsZero() {
			return fmt.Errorf("%w: book level %d needs a valid price and a positive volume", shared.ErrInvalidValue, i)
		}
		if i > 0 && levels[i-1].Price.Cmp(l.Price) != -dir {
			return fmt.Errorf("%w: book levels are not strictly ordered at %d", shared.ErrInvalidValue, i)
		}
	}
	return nil
}

func copyLevels(in []Level) []Level {
	out := make([]Level, len(in))
	copy(out, in)
	return out
}

// CapturedAt returns the snapshot instant (UTC).
func (b Book) CapturedAt() time.Time { return b.capturedAt }

// Bids returns a copy of the bids, best first.
func (b Book) Bids() []Level { return copyLevels(b.bids) }

// Asks returns a copy of the asks, best first.
func (b Book) Asks() []Level { return copyLevels(b.asks) }

// Mid is floor((best bid + best ask) / 2) at price scale; ErrInvalidValue when there are no asks.
func (b Book) Mid() (shared.Price, error) {
	if len(b.asks) == 0 || len(b.bids) == 0 {
		return shared.Price{}, fmt.Errorf("%w: mid needs bids and asks", shared.ErrInvalidValue)
	}
	sum := new(big.Int).Add(b.bids[0].Price.Micros(), b.asks[0].Price.Micros())
	return shared.NewPrice(sum.Rsh(sum, 1))
}

// WalkSell sells floor(sale / ref) tokens into the bids, best first. TokensSold
// is min(intended, total bid volume); Proceeds is the exact sum rounded down;
// AveragePrice is Proceeds-exact / TokensSold rounded down (zero Price when
// nothing sold); Impact is floor((ref*tokens - proceeds) * 10000 / (ref*tokens))
// from the exact (unrounded) values, at least 0; FilledFraction is
// floor(sold * 10000 / intended). Invalid ref or sale, or sale below one
// quantity unit, is ErrInvalidValue.
func (b Book) WalkSell(ref shared.Price, sale shared.Money) (ports.ImpactPoint, error) {
	if !ref.IsValid() || !sale.IsValid() || sale.Sign() <= 0 {
		return ports.ImpactPoint{}, fmt.Errorf("%w: walk needs a valid reference and a positive sale", shared.ErrInvalidValue)
	}
	intended, err := shared.QuantityForMoney(sale, ref, shared.RoundDown)
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	if intended.IsZero() {
		return ports.ImpactPoint{}, fmt.Errorf("%w: sale is below one quantity unit", shared.ErrInvalidValue)
	}
	sold, exact := b.fill(intended.Units())
	return buildPoint(ref, sale, intended.Units(), sold, exact)
}

// fill sells up to want units into the bids; exact is the proceeds at
// quantity-units x price-micros scale.
func (b Book) fill(want *big.Int) (sold, exact *big.Int) {
	sold, exact = new(big.Int), new(big.Int)
	for _, l := range b.bids {
		left := new(big.Int).Sub(want, sold)
		if left.Sign() <= 0 {
			break
		}
		take := l.Volume.Units()
		if take.Cmp(left) > 0 {
			take = left
		}
		sold.Add(sold, take)
		exact.Add(exact, new(big.Int).Mul(take, l.Price.Micros()))
	}
	return sold, exact
}

func buildPoint(ref shared.Price, sale shared.Money, intended, sold, exact *big.Int) (ports.ImpactPoint, error) {
	tokens, err := shared.NewQuantity(sold)
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	proceeds, err := shared.NewMoney(new(big.Int).Div(exact, pow10(shared.QuantityDecimals)))
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	filled, err := shared.NewBasisPoints(ratioBP(sold, intended))
	if err != nil {
		return ports.ImpactPoint{}, err
	}
	pt := ports.ImpactPoint{SaleSize: sale, TokensSold: tokens, FilledFraction: filled, Proceeds: proceeds}
	if sold.Sign() == 0 {
		return pt, nil
	}
	if pt.AveragePrice, err = shared.NewPrice(new(big.Int).Div(exact, sold)); err != nil {
		return ports.ImpactPoint{}, err
	}
	notional := new(big.Int).Mul(ref.Micros(), sold)
	short := new(big.Int).Sub(notional, exact)
	if short.Sign() < 0 {
		short.SetInt64(0)
	}
	pt.Impact, err = shared.NewBasisPoints(ratioBP(short, notional))
	return pt, err
}

// ratioBP is floor(num * 10000 / den).
func ratioBP(num, den *big.Int) int64 {
	v := new(big.Int).Mul(num, big.NewInt(shared.BasisPointsDenominator))
	return v.Div(v, den).Int64()
}

func pow10(n uint32) *big.Int {
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

// Snapshot walks the book at each size (strictly ascending) against ref = Mid
// and returns the Kraken-book curve: Source ImpactSourceKrakenBook,
// ReferencePrice Mid, CapturedAt the book's, Route as given.
func (b Book) Snapshot(asset shared.AssetID, route string, sizes []shared.Money) (ports.PoolSnapshot, error) {
	if len(sizes) == 0 {
		return ports.PoolSnapshot{}, fmt.Errorf("%w: no sale sizes", shared.ErrInvalidValue)
	}
	mid, err := b.Mid()
	if err != nil {
		return ports.PoolSnapshot{}, err
	}
	points := make([]ports.ImpactPoint, 0, len(sizes))
	for i, s := range sizes {
		if i > 0 && s.Cmp(sizes[i-1]) <= 0 {
			return ports.PoolSnapshot{}, fmt.Errorf("%w: sale sizes must be strictly ascending", shared.ErrInvalidValue)
		}
		p, err := b.WalkSell(mid, s)
		if err != nil {
			return ports.PoolSnapshot{}, err
		}
		points = append(points, p)
	}
	return ports.PoolSnapshot{Asset: asset, Source: ports.ImpactSourceKrakenBook, CapturedAt: b.capturedAt, ReferencePrice: mid, Route: route, Points: points}, nil
}
