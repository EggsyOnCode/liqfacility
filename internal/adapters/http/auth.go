package http

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	nethttp "net/http"

	"github.com/EggsyOnCode/liqfacility/internal/config"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// role is what a route demands of the caller's key.
type role int

const (
	roleNone role = iota
	roleAny
	roleProvider
	roleVenue
)

type principal struct {
	kind config.APIKeyKind
	id   string
}

type keyEntry struct {
	hash [sha256.Size]byte
	who  principal
}

// authenticator holds the hashed keys of the configuration (NFR-07, D-43).
type authenticator struct{ keys []keyEntry }

func newAuthenticator(a config.Auth) (*authenticator, error) {
	if len(a.APIKeys) == 0 {
		return nil, fmt.Errorf("%w: no api keys configured", shared.ErrInvalidValue)
	}
	seen := map[string]bool{}
	out := &authenticator{}
	for i, k := range a.APIKeys {
		e, err := toKeyEntry(i, k)
		if err != nil {
			return nil, err
		}
		if seen[k.SHA256Hex] {
			return nil, fmt.Errorf("%w: api key %d duplicates another hash", shared.ErrInvalidValue, i)
		}
		seen[k.SHA256Hex] = true
		out.keys = append(out.keys, e)
	}
	return out, nil
}

func toKeyEntry(i int, k config.APIKey) (keyEntry, error) {
	bad := func(why string) (keyEntry, error) {
		return keyEntry{}, fmt.Errorf("%w: api key %d: %s", shared.ErrInvalidValue, i, why)
	}
	if k.Kind != config.APIKeyProvider && k.Kind != config.APIKeyVenue {
		return bad("kind must be provider or venue")
	}
	if k.Principal == "" {
		return bad("empty principal")
	}
	if len(k.SHA256Hex) != 2*sha256.Size {
		return bad("hash must be 64 hex characters")
	}
	for _, c := range k.SHA256Hex {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return bad("hash must be lower-case hex")
		}
	}
	raw, err := hex.DecodeString(k.SHA256Hex)
	if err != nil {
		return bad("hash must be hex")
	}
	e := keyEntry{who: principal{kind: k.Kind, id: k.Principal}}
	copy(e.hash[:], raw)
	return e, nil
}

// lookup hashes the presented secret and compares it with every stored hash in
// constant time per comparison, without an early exit.
func (a *authenticator) lookup(secret string) (principal, bool) {
	sum := sha256.Sum256([]byte(secret))
	var found principal
	ok := 0
	for _, k := range a.keys {
		m := subtle.ConstantTimeCompare(sum[:], k.hash[:])
		if m == 1 {
			found = k.who
		}
		ok |= m
	}
	return found, ok == 1
}

func unauthorized() error {
	return &apiError{nethttp.StatusUnauthorized, "unauthorized", "a valid X-API-Key is required"}
}

// permits reports whether the principal's kind satisfies the route's role.
func (p principal) permits(r role) bool {
	switch r {
	case roleProvider:
		return p.kind == config.APIKeyProvider
	case roleVenue:
		return p.kind == config.APIKeyVenue
	default:
		return true
	}
}
