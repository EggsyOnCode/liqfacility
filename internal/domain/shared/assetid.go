package shared

import "fmt"

// AssetID identifies a token by symbol, chain and token address. It is
// comparable by value and usable as a map key. The zero value is invalid.
type AssetID struct{ symbol, chain, address string }

// NewAssetID builds an AssetID; all three parts must be non-empty.
func NewAssetID(symbol, chain, address string) (AssetID, error) {
	if symbol == "" || chain == "" || address == "" {
		return AssetID{}, fmt.Errorf("%w: asset id needs symbol, chain and address", ErrInvalidValue)
	}
	return AssetID{symbol: symbol, chain: chain, address: address}, nil
}

// Symbol returns the token symbol.
func (a AssetID) Symbol() string { return a.symbol }

// Chain returns the chain name.
func (a AssetID) Chain() string { return a.chain }

// Address returns the token address.
func (a AssetID) Address() string { return a.address }

// IsValid reports whether a was built by NewAssetID.
func (a AssetID) IsValid() bool { return a.symbol != "" && a.chain != "" && a.address != "" }

// Equal reports value equality.
func (a AssetID) Equal(o AssetID) bool { return a == o }

// String renders symbol@chain:address.
func (a AssetID) String() string { return a.symbol + "@" + a.chain + ":" + a.address }
