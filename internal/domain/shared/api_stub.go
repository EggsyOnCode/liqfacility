package shared

// api_stub.go: TEST-AUTHOR STUB. Declares the exported API the red tests compile
// against; every body panics. The implementer deletes this file and replaces it
// with the real implementation (errors.go, price.go, ...), keeping these signatures.

import (
	"errors"
	"math/big"
	"time"
)

// Sentinel errors (real values so errors.Is works; implementer moves to errors.go).
var (
	ErrMarketOpen         = errors.New("market is open")
	ErrWindowBinding      = errors.New("capacity window is binding")
	ErrInsufficientEscrow = errors.New("insufficient escrow")
	ErrInvalidTransition  = errors.New("invalid state transition")
	ErrStalePrice         = errors.New("stale price")
	ErrConflict           = errors.New("conflict")
	ErrInvalidValue       = errors.New("invalid value")
)

// RoundingMode is an explicit rounding direction. RoundDown = toward -inf (floor),
// RoundUp = toward +inf (ceiling). The zero value is invalid.
type RoundingMode string

const (
	RoundDown RoundingMode = "round_down"
	RoundUp   RoundingMode = "round_up"
)

func (m RoundingMode) IsValid() bool                   { panic("unimplemented") }
func (m RoundingMode) String() string                  { panic("unimplemented") }
func ParseRoundingMode(s string) (RoundingMode, error) { panic("unimplemented") }

// AssetID: symbol + chain + token address.
type AssetID struct{ symbol, chain, address string }

func NewAssetID(symbol, chain, address string) (AssetID, error) { panic("unimplemented") }
func (a AssetID) Symbol() string                                { panic("unimplemented") }
func (a AssetID) Chain() string                                 { panic("unimplemented") }
func (a AssetID) Address() string                               { panic("unimplemented") }
func (a AssetID) IsValid() bool                                 { panic("unimplemented") }
func (a AssetID) Equal(o AssetID) bool                          { panic("unimplemented") }
func (a AssetID) String() string                                { panic("unimplemented") }

// BasisPoints: integer 0..10000.
type BasisPoints struct{ v int64 }

func NewBasisPoints(v int64) (BasisPoints, error) { panic("unimplemented") }
func (b BasisPoints) Value() int64                { panic("unimplemented") }
func (b BasisPoints) Complement() BasisPoints     { panic("unimplemented") }
func (b BasisPoints) Equal(o BasisPoints) bool    { panic("unimplemented") }
func (b BasisPoints) Cmp(o BasisPoints) int       { panic("unimplemented") }

// Price: USD per token, 6dp, strictly positive. Micros() returns a copy.
type Price struct{ v *big.Int }

func NewPrice(micros *big.Int) (Price, error) { panic("unimplemented") }
func ParsePrice(s string) (Price, error)      { panic("unimplemented") }
func PriceFromDecimal(units *big.Int, decimals uint32, mode RoundingMode) (Price, error) {
	panic("unimplemented")
}
func (p Price) Micros() *big.Int   { panic("unimplemented") }
func (p Price) String() string     { panic("unimplemented") }
func (p Price) IsValid() bool      { panic("unimplemented") }
func (p Price) Equal(o Price) bool { panic("unimplemented") }
func (p Price) Cmp(o Price) int    { panic("unimplemented") }

// Quantity: token amount, 18dp, non-negative (zero allowed via constructor).
type Quantity struct{ v *big.Int }

func NewQuantity(units *big.Int) (Quantity, error) { panic("unimplemented") }
func ParseQuantity(s string) (Quantity, error)     { panic("unimplemented") }
func QuantityFromDecimal(units *big.Int, decimals uint32, mode RoundingMode) (Quantity, error) {
	panic("unimplemented")
}
func (q Quantity) Units() *big.Int                  { panic("unimplemented") }
func (q Quantity) String() string                   { panic("unimplemented") }
func (q Quantity) IsValid() bool                    { panic("unimplemented") }
func (q Quantity) IsZero() bool                     { panic("unimplemented") }
func (q Quantity) Equal(o Quantity) bool            { panic("unimplemented") }
func (q Quantity) Cmp(o Quantity) int               { panic("unimplemented") }
func (q Quantity) Add(o Quantity) (Quantity, error) { panic("unimplemented") }
func (q Quantity) Sub(o Quantity) (Quantity, error) { panic("unimplemented") }
func (q Quantity) ScaleBP(bp BasisPoints, mode RoundingMode) (Quantity, error) {
	panic("unimplemented")
}

// Money: USD amount, 6dp, signed.
type Money struct{ v *big.Int }

func NewMoney(micros *big.Int) (Money, error) { panic("unimplemented") }
func ParseMoney(s string) (Money, error)      { panic("unimplemented") }
func MoneyFromDecimal(units *big.Int, decimals uint32, mode RoundingMode) (Money, error) {
	panic("unimplemented")
}
func (m Money) Micros() *big.Int                                         { panic("unimplemented") }
func (m Money) String() string                                           { panic("unimplemented") }
func (m Money) IsValid() bool                                            { panic("unimplemented") }
func (m Money) Sign() int                                                { panic("unimplemented") }
func (m Money) Equal(o Money) bool                                       { panic("unimplemented") }
func (m Money) Cmp(o Money) int                                          { panic("unimplemented") }
func (m Money) Add(o Money) (Money, error)                               { panic("unimplemented") }
func (m Money) Sub(o Money) (Money, error)                               { panic("unimplemented") }
func (m Money) Neg() (Money, error)                                      { panic("unimplemented") }
func (m Money) ScaleBP(bp BasisPoints, mode RoundingMode) (Money, error) { panic("unimplemented") }

// Notional = quantity x price, scaled to Money (6dp), rounded per mode.
func Notional(q Quantity, p Price, mode RoundingMode) (Money, error) { panic("unimplemented") }

// QuantityForMoney = money / price, scaled to Quantity (18dp), rounded per mode. Money must be >= 0.
func QuantityForMoney(m Money, p Price, mode RoundingMode) (Quantity, error) {
	panic("unimplemented")
}

// DiscountedPrice = reference x (10000 - discount) / 10000, rounded down; result must be > 0.
type DiscountedPrice struct {
	ref  Price
	disc BasisPoints
	out  Price
}

func NewDiscountedPrice(ref Price, discount BasisPoints) (DiscountedPrice, error) {
	panic("unimplemented")
}
func (d DiscountedPrice) Price() Price                 { panic("unimplemented") }
func (d DiscountedPrice) Reference() Price             { panic("unimplemented") }
func (d DiscountedPrice) Discount() BasisPoints        { panic("unimplemented") }
func (d DiscountedPrice) IsValid() bool                { panic("unimplemented") }
func (d DiscountedPrice) Equal(o DiscountedPrice) bool { panic("unimplemented") }

// CapacityWindow: start < end, length <= max (max > 0).
type CapacityWindow struct{ start, end time.Time }

func NewCapacityWindow(start, end time.Time, maxLength time.Duration) (CapacityWindow, error) {
	panic("unimplemented")
}
func (w CapacityWindow) Start() time.Time            { panic("unimplemented") }
func (w CapacityWindow) End() time.Time              { panic("unimplemented") }
func (w CapacityWindow) Duration() time.Duration     { panic("unimplemented") }
func (w CapacityWindow) IsValid() bool               { panic("unimplemented") }
func (w CapacityWindow) Equal(o CapacityWindow) bool { panic("unimplemented") }

// Sequence: monotonic uint64, 0 invalid (first issued is 1).
type Sequence struct{ v uint64 }

func NewSequence(v uint64) (Sequence, error) { panic("unimplemented") }
func (s Sequence) Value() uint64             { panic("unimplemented") }
func (s Sequence) IsValid() bool             { panic("unimplemented") }
func (s Sequence) Next() (Sequence, error)   { panic("unimplemented") }
func (s Sequence) Cmp(o Sequence) int        { panic("unimplemented") }
func (s Sequence) Equal(o Sequence) bool     { panic("unimplemented") }

// MarketPhase: string enum.
type MarketPhase string

const (
	MarketPhaseOpen      MarketPhase = "open"
	MarketPhaseClosed    MarketPhase = "closed"
	MarketPhaseReopening MarketPhase = "reopening"
)

func (p MarketPhase) IsValid() bool                  { panic("unimplemented") }
func (p MarketPhase) String() string                 { panic("unimplemented") }
func ParseMarketPhase(s string) (MarketPhase, error) { panic("unimplemented") }
