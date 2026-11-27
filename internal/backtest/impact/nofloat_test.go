package impact_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NFR-03 and FR-BL-05: the impact model, the file depth adapter and the runner
// loaders are fixed-point only. The repository gate covers domain and app; this
// pins the same rule for the benchmark packages.
func TestNFR_03_NoFloatInBenchmarkPackages(t *testing.T) {
	dirs := []string{".", "../../adapters/pooldepth", "../runner"}
	forbiddenIdents := map[string]bool{"float32": true, "float64": true, "ParseFloat": true, "FormatFloat": true, "Float64": true, "Float32": true, "NewFloat": true}
	checked := 0
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), f, src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			checked++
			ast.Inspect(parsed, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.Ident:
					if forbiddenIdents[x.Name] {
						t.Errorf("%s: forbidden identifier %s", f, x.Name)
					}
				case *ast.BasicLit:
					if x.Kind == token.FLOAT {
						t.Errorf("%s: float literal %s", f, x.Value)
					}
				}
				return true
			})
		}
	}
	if checked < 3 {
		t.Fatalf("only %d source files scanned; the packages must exist", checked)
	}
}
