package archtest

import (
	"fmt"
	"sort"
	"strings"
)

// ModulePath is the Go module whose layering is enforced.
const ModulePath = "github.com/EggsyOnCode/liqfacility"

// Graph maps a package import path to the import paths of its non-test
// imports. Only packages of the module need to appear as keys.
type Graph map[string][]string

func rel(path string) (string, bool) {
	if path == ModulePath {
		return "", true
	}
	r, ok := strings.CutPrefix(path, ModulePath+"/")
	return r, ok
}

// isStdlib reports whether an import path is in the standard library: its
// first element has no dot and it is not inside the module.
func isStdlib(path string) bool {
	if _, in := rel(path); in {
		return false
	}
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// layer returns the architecture layer prefix a module-relative path belongs to.
func underPrefix(r, prefix string) bool { return r == prefix || strings.HasPrefix(r, prefix+"/") }

// domainContext returns the context directory of a domain package
// (internal/domain/<context>/...), or "" when the package is not in the domain.
func domainContext(r string) string {
	rest, ok := strings.CutPrefix(r, "internal/domain/")
	if !ok {
		return ""
	}
	ctx, _, _ := strings.Cut(rest, "/")
	return ctx
}

// Check applies SRS 6.3 rules 1 to 3 as amended by D-18 and returns every
// violation, sorted. An empty result means the architecture holds.
//
//	Rule 1: internal/domain imports only the standard library and domain
//	        packages; a context imports only domain/shared, domain/events and
//	        itself, never another context; shared imports only itself; events
//	        imports only shared and itself.
//	Rule 2: contexts collaborate through events handled in app, which follows
//	        from rule 1 (contexts cannot import each other).
//	Rule 3: internal/app does not import adapters (or cmd, backtest); it may
//	        import the standard library, domain, ports and other app packages.
//	D-L8-08: internal/ports/porttest may also import internal/ports.
//	D-18:   internal/ports imports only the standard library and domain
//	        packages (aggregates included).
func Check(g Graph) []string {
	var out []string
	for pkg, imports := range g {
		r, ok := rel(pkg)
		if !ok {
			continue
		}
		for _, imp := range imports {
			if v := checkImport(r, imp); v != "" {
				out = append(out, fmt.Sprintf("%s imports %s: %s", pkg, imp, v))
			}
		}
	}
	sort.Strings(out)
	return out
}

func checkImport(from, imp string) string {
	if isStdlib(imp) {
		return ""
	}
	to, internal := rel(imp)
	switch {
	case underPrefix(from, "internal/domain"):
		return checkDomain(from, to, internal)
	case underPrefix(from, "internal/app"):
		return checkApp(imp, to, internal)
	case from == "internal/ports/porttest":
		if !internal || (to != "internal/ports" && !underPrefix(to, "internal/domain")) {
			return "porttest may import only the standard library, ports and domain (D-L8-08)"
		}
	case underPrefix(from, "internal/ports"):
		if !internal || !underPrefix(to, "internal/domain") {
			return "ports may import only the standard library and domain (D-18)"
		}
	}
	return ""
}

func checkDomain(from, to string, internal bool) string {
	if !internal {
		return "domain may import only the standard library (rule 1)"
	}
	toCtx := domainContext(to)
	if toCtx == "" {
		return "domain may import only the standard library and domain packages (rule 1)"
	}
	fromCtx := domainContext(from)
	if fromCtx == toCtx {
		return ""
	}
	switch fromCtx {
	case "shared":
		return "domain/shared imports nothing outside itself (rule 1)"
	case "events":
		if toCtx != "shared" {
			return "domain/events may import only domain/shared (rule 1)"
		}
	default:
		if toCtx != "shared" && toCtx != "events" {
			return fmt.Sprintf("context %q may not import context %q; collaborate through events in app (rules 1 and 2)", fromCtx, toCtx)
		}
	}
	return ""
}

func checkApp(imp, to string, internal bool) string {
	if !internal {
		return "app may import only the standard library, domain, ports and app (rule 3)"
	}
	switch {
	case underPrefix(to, "internal/domain"), underPrefix(to, "internal/ports"), underPrefix(to, "internal/app"):
		return ""
	case underPrefix(to, "internal/adapters"):
		return "app must not import adapters; inject them through ports in cmd (rule 3)"
	default:
		return "app may import only the standard library, domain, ports and app (rule 3)"
	}
}
