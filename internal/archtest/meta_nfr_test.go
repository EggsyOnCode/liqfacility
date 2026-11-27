package archtest_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const repoRoot = "../.."

// NFR-01: invariants I1-I9 are verified by property-based tests on every CI run.
// Every invariant must have at least one TestI<n>_ function, and at least one of
// them must sit in a file that imports pgregory.net/rapid and calls rapid.Check.
func TestNFR_01_PropertyTestsExistForEveryInvariantAndUseRapid(t *testing.T) {
	re := regexp.MustCompile(`^TestI([1-9])_`)
	declared := map[string]bool{}
	propertyBacked := map[string]bool{}
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".tools", ".worktrees", "lib", "node_modules", "out", "cache":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
		if err != nil {
			return err
		}
		usesRapid := false
		for _, imp := range f.Imports {
			if imp.Path.Value == `"pgregory.net/rapid"` {
				usesRapid = true
			}
		}
		callsCheck := usesRapid && strings.Contains(string(src), "rapid.Check(")
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			if m := re.FindStringSubmatch(fn.Name.Name); m != nil {
				declared[m[1]] = true
				if callsCheck {
					propertyBacked[m[1]] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"} {
		if !declared[n] {
			t.Errorf("no test function TestI%s_... exists for invariant I%s", n, n)
		} else if !propertyBacked[n] {
			t.Errorf("invariant I%s has TestI%s_ tests but none lives in a file that imports pgregory.net/rapid and calls rapid.Check", n, n)
		}
	}
}

// NFR-13 and D-03: `make ci` includes every gate the spec names.
func TestNFR_13_MakefileCITargetIncludesEveryGate(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	mk := string(raw)
	m := regexp.MustCompile(`(?m)^ci:(.*)$`).FindStringSubmatch(mk)
	if m == nil {
		t.Fatal("Makefile has no ci target")
	}
	have := map[string]bool{}
	for _, dep := range strings.Fields(m[1]) {
		have[dep] = true
	}
	for _, dep := range []string{"fmt-check", "vet", "lint", "staticcheck", "test", "cover", "arch", "trace", "forge-test"} {
		if !have[dep] {
			t.Errorf("ci target lacks %q (has %v)", dep, strings.Fields(m[1]))
		}
	}
	recipe := func(target string) string {
		re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(target) + `:.*\n((?:\t.*\n?)*)`)
		r := re.FindStringSubmatch(mk)
		if r == nil {
			t.Fatalf("Makefile has no %s target", target)
		}
		return r[1]
	}
	if r := recipe("test"); !strings.Contains(r, "go test") || !strings.Contains(r, "-race") {
		t.Errorf("test target must run go test with -race, has %q", r)
	}
	if r := recipe("cover"); !strings.Contains(r, "coverage.sh") {
		t.Errorf("cover target must run scripts/gates/coverage.sh, has %q", r)
	}
	cov, err := os.ReadFile(filepath.Join(repoRoot, "scripts", "gates", "coverage.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`THRESHOLD="\$\{THRESHOLD:-90\}"`).Match(cov) {
		t.Error("coverage gate threshold is not 90")
	}
	if r := recipe("trace"); !strings.Contains(r, "traceability.sh") {
		t.Errorf("trace target must run the traceability gate, has %q", r)
	}
	if r := recipe("forge-test"); !strings.Contains(r, "forge test") {
		t.Errorf("forge-test target must run forge test, has %q", r)
	}
	if r := recipe("arch"); !strings.Contains(r, "archtest") {
		t.Errorf("arch target must run the archtest package, has %q", r)
	}
	for _, tgt := range []string{"fmt-check", "vet", "lint", "staticcheck"} {
		if recipe(tgt) == "" {
			t.Errorf("%s target has no recipe", tgt)
		}
	}
}
