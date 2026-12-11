package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// registryName is the file, in a package's own tests, that holds its
// protocolSites registry.
const registryName = "protocol_sites_test.go"

// registeredSites reads the protocolSites keys of every registryName file
// in the module at root, outside the skipped trees, from source (they live in
// packages' tests, which can't be imported): key -> its registry, from root.
// problems describes each key outside its own package's registry and each
// key found in a second registry.
func registeredSites(t *testing.T, root string) (sites map[string]string, problems []string) {
	t.Helper()
	sites = map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			// Go ignores dot directories (.git) too: no package lives there.
			if rel != "." && (isSkipped(rel) || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != registryName {
			return nil
		}
		for _, k := range registryKeys(t, path) {
			if !ownsKey(rel, k) {
				problems = append(problems, fmt.Sprintf("%s is in %s: move it to its own package's %s", k, rel, registryName))
			}
			if prev, ok := sites[k]; ok {
				problems = append(problems, fmt.Sprintf("%s is in both %s and %s", k, prev, rel))
				continue
			}
			sites[k] = rel
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return sites, problems
}

// ownsKey reports whether the registry at reg (from the module root) may
// hold key: only one of its own package's functions.
func ownsKey(reg, key string) bool {
	file, _, _ := strings.Cut(key, ":")
	return path.Dir(file) == path.Dir(reg)
}

// registryKeys is the keys of the protocolSites map literal in path.
func registryKeys(t *testing.T, path string) []string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the registry: %v", err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	var lit *ast.CompositeLit
	ast.Inspect(f, func(n ast.Node) bool {
		if vs, ok := n.(*ast.ValueSpec); ok && len(vs.Names) == 1 && vs.Names[0].Name == "protocolSites" && len(vs.Values) == 1 {
			lit, _ = vs.Values[0].(*ast.CompositeLit)
		}
		return lit == nil
	})
	if lit == nil {
		t.Fatalf("%s: no `var protocolSites = map[string]...{...}` literal", path)
	}
	for _, el := range lit.Elts {
		var bl *ast.BasicLit
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			bl, _ = kv.Key.(*ast.BasicLit)
		}
		if bl == nil || bl.Kind != token.STRING {
			t.Fatalf("%s: every protocolSites key must be a string literal", path)
		}
		k, err := strconv.Unquote(bl.Value)
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k)
	}
	return keys
}

// Registry keys come from every protocol_sites_test.go in the module, the
// root package's included, outside the skipped trees. A key must be in its
// own package's registry and in only one.
func TestGuardReadsEveryRegistry(t *testing.T) {
	root := t.TempDir()
	reg := func(dir string, keys ...string) {
		s := "package x\n\nvar protocolSites = map[string]struct{ Neutral string }{\n"
		for _, k := range keys {
			s += "\t" + strconv.Quote(k) + ": {Neutral: \"n\"},\n"
		}
		writeFile(t, filepath.Join(root, filepath.FromSlash(dir), registryName), s+"}\n")
	}
	reg("internal/a", "internal/a/a.go:A")
	reg("internal/b/c", "internal/b/c/c.go:T.C")
	reg(".", "f.go:F")
	reg("testdata/x", "testdata/x/x.go:X")
	reg("examples/e", "examples/e/e.go:E")
	reg("internal/archtest", "internal/archtest/a.go:A")
	got, problems := registeredSites(t, root)
	want := []string{"f.go:F", "internal/a/a.go:A", "internal/b/c/c.go:T.C"}
	if !slices.Equal(slices.Sorted(maps.Keys(got)), want) || len(problems) != 0 {
		t.Errorf("registeredSites = %v (problems %q), want keys %q", got, problems, want)
	}
	if got["f.go:F"] != "protocol_sites_test.go" || got["internal/b/c/c.go:T.C"] != "internal/b/c/protocol_sites_test.go" {
		t.Errorf("registries = %v", got)
	}

	reg("internal/d", "internal/a/a.go:A", "f.go:G")
	_, problems = registeredSites(t, root)
	if want := []string{
		"internal/a/a.go:A is in internal/d/protocol_sites_test.go: move it to its own package's protocol_sites_test.go",
		"internal/a/a.go:A is in both internal/a/protocol_sites_test.go and internal/d/protocol_sites_test.go",
		"f.go:G is in internal/d/protocol_sites_test.go: move it to its own package's protocol_sites_test.go",
	}; !slices.Equal(problems, want) {
		t.Errorf("problems = %q, want %q", problems, want)
	}
}
