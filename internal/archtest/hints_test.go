package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// appHint matches what only the plugit app has: its commands, its flags, its
// config file and that file's keys.
var appHint = regexp.MustCompile(`(?i)\bplugit (add|auth|call|edit|run|serve|sync|try)\b|(^|[\s(])--[a-z]{2,}|plugit\.yaml|plugit log\b|` +
	`\b(network\.allow_|policy\.mode|source\.format|graphql\.(max_|selection_)|auth\.(header|param|type)|har\.(params|templating))|\b(literal|keyring|env):`)

// A library string must not tell its reader to use the app: programs that
// embed plugit-core have no plugit command or plugit.yaml. The app adds its
// own hints.
func TestNoAppHintsInLibraryText(t *testing.T) {
	root := moduleRoot(t, ".")
	literals := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if rel != "." && (isSkipped(filepath.ToSlash(rel)) || rel == "site" || strings.HasPrefix(d.Name(), ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				literals++
				if appHint.MatchString(strings.Trim(l.Value, "\"`")) {
					t.Errorf("%s:%d: %s names an app command, flag or config key: say what to do in neutral words",
						filepath.ToSlash(rel), fset.Position(l.Pos()).Line, l.Value)
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if literals == 0 {
		t.Fatal("found no string literals to check")
	}
}
