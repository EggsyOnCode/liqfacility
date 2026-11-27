package shared_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// NFR-03: no float anywhere in the package (production files).
func TestNFR_03_NoFloatInSharedKernel(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(".", n), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(node ast.Node) bool {
			switch x := node.(type) {
			case *ast.Ident:
				if x.Name == "float32" || x.Name == "float64" {
					t.Errorf("%s: forbidden %s", fset.Position(x.Pos()), x.Name)
				}
			case *ast.BasicLit:
				if x.Kind == token.FLOAT {
					t.Errorf("%s: float literal %s", fset.Position(x.Pos()), x.Value)
				}
			case *ast.ImportSpec:
				if x.Path.Value == `"math/rand"` || x.Path.Value == `"math/rand/v2"` {
					t.Errorf("%s: nondeterminism import %s", fset.Position(x.Pos()), x.Path.Value)
				}
			}
			return true
		})
	}
}

// NFR-03 / §3.3: no exported fields, and no float kinds reachable from any value object.
func TestNFR_03_ValueObjectsHaveNoExportedFieldsNorFloats(t *testing.T) {
	types := []reflect.Type{
		reflect.TypeOf(shared.AssetID{}), reflect.TypeOf(shared.BasisPoints{}),
		reflect.TypeOf(shared.Price{}), reflect.TypeOf(shared.Quantity{}),
		reflect.TypeOf(shared.Money{}), reflect.TypeOf(shared.DiscountedPrice{}),
		reflect.TypeOf(shared.CapacityWindow{}), reflect.TypeOf(shared.Sequence{}),
	}
	for _, ty := range types {
		for i := 0; i < ty.NumField(); i++ {
			f := ty.Field(i)
			if f.IsExported() {
				t.Errorf("%s has exported field %s", ty.Name(), f.Name)
			}
			assertNoFloat(t, ty.Name()+"."+f.Name, f.Type, map[reflect.Type]bool{})
		}
	}
}

func assertNoFloat(t *testing.T, path string, ty reflect.Type, seen map[reflect.Type]bool) {
	if seen[ty] {
		return
	}
	seen[ty] = true
	switch ty.Kind() {
	case reflect.Float32, reflect.Float64:
		t.Errorf("%s is a float", path)
	case reflect.Pointer, reflect.Slice, reflect.Array:
		assertNoFloat(t, path, ty.Elem(), seen)
	case reflect.Struct:
		for i := 0; i < ty.NumField(); i++ {
			assertNoFloat(t, path+"."+ty.Field(i).Name, ty.Field(i).Type, seen)
		}
	}
}

// NFR-03: overflow impossible by construction; values far beyond 256 bits stay exact.
func TestNFR_03_NoOverflowAtExtremes(t *testing.T) {
	huge := pow10(200)
	q := mustQty(t, huge)
	sum, err := q.Add(q)
	if err != nil || sum.Units().Cmp(new(big.Int).Mul(huge, bi(2))) != 0 {
		t.Fatalf("Add 10^200: %v", err)
	}
	p, _ := shared.NewPrice(huge)
	m, err := shared.Notional(q, p, shared.RoundUp)
	if err != nil {
		t.Fatal(err)
	}
	if m.Micros().Cmp(pow10(200+200-18)) != 0 {
		t.Fatal("Notional 10^200 x 10^200 inexact")
	}
	back, err := shared.QuantityForMoney(m, p, shared.RoundDown)
	if err != nil || back.Units().Cmp(pow10(200)) != 0 {
		t.Fatalf("QuantityForMoney at extremes: %v", err)
	}
}

// Sentinel errors must exist, be distinct, and be matchable with errors.Is through wrapping.
func TestD13_ErrorSentinels(t *testing.T) {
	all := map[string]error{
		"ErrMarketOpen":         shared.ErrMarketOpen,
		"ErrWindowBinding":      shared.ErrWindowBinding,
		"ErrInsufficientEscrow": shared.ErrInsufficientEscrow,
		"ErrInvalidTransition":  shared.ErrInvalidTransition,
		"ErrStalePrice":         shared.ErrStalePrice,
		"ErrConflict":           shared.ErrConflict,
		"ErrInvalidValue":       shared.ErrInvalidValue,
	}
	for n, e := range all {
		if e == nil || e.Error() == "" {
			t.Errorf("%s must be a non-nil error with a message", n)
		}
		wrapped := wrap(e)
		if !errors.Is(wrapped, e) {
			t.Errorf("%s not matchable through wrapping", n)
		}
		for n2, e2 := range all {
			if n != n2 && errors.Is(e, e2) {
				t.Errorf("%s must not match %s", n, n2)
			}
		}
	}
}

func wrap(e error) error { return errors.Join(errors.New("ctx"), e) }
