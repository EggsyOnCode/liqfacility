package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// Boundary limits (NFR-08).
const (
	maxStringLen   = 128
	maxDecimalLen  = 64
	maxJSONDepth   = 8
	errMsgInvalid  = "invalid request"
	errMsgBadField = "invalid field: "
)

var errMalformed = errors.New("malformed json")

// parseStrict parses exactly one JSON value from b: duplicate object keys,
// trailing data and nesting beyond maxJSONDepth are errors. Numbers stay
// json.Number so no float is ever involved.
func parseStrict(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	v, err := parseValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errMalformed
	}
	return v, nil
}

func parseValue(dec *json.Decoder, depth int) (any, error) {
	if depth > maxJSONDepth {
		return nil, errMalformed
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, errMalformed
	}
	d, isDelim := tok.(json.Delim)
	if !isDelim {
		return tok, nil
	}
	if d == '[' {
		return parseArray(dec, depth)
	}
	return parseObject(dec, depth)
}

func parseArray(dec *json.Decoder, depth int) (any, error) {
	out := []any{}
	for dec.More() {
		v, err := parseValue(dec, depth+1)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if _, err := dec.Token(); err != nil {
		return nil, errMalformed
	}
	return out, nil
}

func parseObject(dec *json.Decoder, depth int) (any, error) {
	out := map[string]any{}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, errMalformed
		}
		key, ok := kt.(string)
		if !ok {
			return nil, errMalformed
		}
		if _, dup := out[key]; dup {
			return nil, errMalformed
		}
		v, err := parseValue(dec, depth+1)
		if err != nil {
			return nil, err
		}
		out[key] = v
	}
	if _, err := dec.Token(); err != nil {
		return nil, errMalformed
	}
	return out, nil
}

// canonical re-encodes a parsed value with sorted keys and no whitespace, so
// two bodies with the same semantics have the same bytes (FR-API-03).
func canonical(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// fields reads typed members of one JSON object, remembering the first
// failure. Errors name the field and never echo input (NFR-08).
type fields struct {
	m    map[string]any
	used map[string]bool
	err  error
}

func newFields(v any) *fields {
	f := &fields{used: map[string]bool{}}
	m, ok := v.(map[string]any)
	if !ok {
		f.err = badRequest(errMsgInvalid)
		return f
	}
	f.m = m
	return f
}

func (f *fields) fail(name string) {
	if f.err == nil {
		f.err = badRequest(errMsgBadField + name)
	}
}

func (f *fields) raw(name string, required bool) (any, bool) {
	if f.err != nil {
		return nil, false
	}
	f.used[name] = true
	v, ok := f.m[name]
	if !ok {
		if required {
			f.fail(name)
		}
		return nil, false
	}
	return v, true
}

// done fails when the object holds a member nobody asked for.
func (f *fields) done() error {
	if f.err != nil {
		return f.err
	}
	for k := range f.m {
		if !f.used[k] {
			return badRequest("unknown field")
		}
	}
	return nil
}

func (f *fields) text(name string, required bool, id bool) string {
	v, ok := f.raw(name, required)
	if !ok {
		return ""
	}
	s, isStr := v.(string)
	if !isStr || !validText(s, id) {
		f.fail(name)
		return ""
	}
	return s
}

func (f *fields) str(name string) string { return f.text(name, true, false) }
func (f *fields) id(name string) string  { return f.text(name, true, true) }

// optionalID returns the member and whether it was present.
func (f *fields) optionalID(name string) (string, bool) {
	_, present := f.raw(name, false)
	if !present {
		return "", false
	}
	delete(f.used, name)
	return f.text(name, true, true), true
}

func (f *fields) decimal(name string, required bool) (string, bool) {
	v, ok := f.raw(name, required)
	if !ok {
		return "", false
	}
	s, isStr := v.(string)
	if !isStr || len(s) == 0 || len(s) > maxDecimalLen {
		f.fail(name)
		return "", false
	}
	return s, true
}

func (f *fields) quantity(name string) shared.Quantity {
	s, ok := f.decimal(name, true)
	if !ok {
		return shared.Quantity{}
	}
	q, err := shared.ParseQuantity(s)
	if err != nil || q.IsZero() {
		f.fail(name)
	}
	return q
}

func (f *fields) price(name string) shared.Price {
	s, ok := f.decimal(name, true)
	if !ok {
		return shared.Price{}
	}
	p, err := shared.ParsePrice(s)
	if err != nil {
		f.fail(name)
	}
	return p
}

// money reads a decimal amount; positive demands a strictly positive value,
// otherwise it must be non-negative. An absent optional member is ZeroMoney (D-62).
func (f *fields) money(name string, required, positive bool) shared.Money {
	s, ok := f.decimal(name, required)
	if !ok {
		return shared.ZeroMoney()
	}
	m, err := shared.ParseMoney(s)
	if err != nil || m.Sign() < 0 || (positive && m.Sign() == 0) {
		f.fail(name)
	}
	return m
}

func (f *fields) basisPoints(name string, required bool) shared.BasisPoints {
	v, ok := f.raw(name, required)
	if !ok {
		return shared.BasisPoints{}
	}
	n, isNum := v.(json.Number)
	if !isNum {
		f.fail(name)
		return shared.BasisPoints{}
	}
	i, err := strconv.ParseInt(n.String(), 10, 64)
	if err != nil {
		f.fail(name)
		return shared.BasisPoints{}
	}
	bp, err := shared.NewBasisPoints(i)
	if err != nil {
		f.fail(name)
	}
	return bp
}

func (f *fields) timestamp(name string) time.Time {
	v, ok := f.raw(name, true)
	if !ok {
		return time.Time{}
	}
	s, isStr := v.(string)
	if !isStr {
		f.fail(name)
		return time.Time{}
	}
	t, err := parseTime(s)
	if err != nil {
		f.fail(name)
	}
	return t
}

func (f *fields) asset(name string) shared.AssetID {
	v, ok := f.raw(name, true)
	if !ok {
		return shared.AssetID{}
	}
	sub := newFields(v)
	symbol, chain, address := sub.id("symbol"), sub.id("chain"), sub.id("address")
	if sub.done() != nil {
		f.fail(name)
		return shared.AssetID{}
	}
	a, err := shared.NewAssetID(symbol, chain, address)
	if err != nil {
		f.fail(name)
	}
	return a
}

func parseTime(s string) (time.Time, error) {
	if len(s) > maxStringLen {
		return time.Time{}, errMalformed
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, errMalformed
	}
	return t.UTC(), nil
}

// validText accepts non-empty UTF-8 of bounded length without control or
// format characters; an identifier additionally has no whitespace.
func validText(s string, id bool) bool {
	if s == "" || len(s) > maxStringLen || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) || r == utf8.RuneError {
			return false
		}
		if id && (unicode.IsSpace(r) || r == '/') {
			return false
		}
	}
	return true
}

// decimalString renders a scaled integer without trailing zeros: "12.5", "0", "-1".
func decimalString(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

func quantityString(q shared.Quantity) string {
	if !q.IsValid() {
		return ""
	}
	return decimalString(q.String())
}

func priceString(p shared.Price) string {
	if !p.IsValid() {
		return ""
	}
	return decimalString(p.String())
}

func moneyString(m shared.Money) string {
	if !m.IsValid() {
		return ""
	}
	return decimalString(m.String())
}

// quantityFloat converts for Prometheus only; the exposition format is float64.
func quantityFloat(q shared.Quantity) float64 {
	if !q.IsValid() {
		return 0
	}
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shared.QuantityDecimals)), nil)
	f, _ := new(big.Rat).SetFrac(q.Units(), den).Float64()
	return f
}
