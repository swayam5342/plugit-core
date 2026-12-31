// Package tutorialtest is the small test kit the tutorial steps share: it
// finds the Petstore spec, starts fake upstreams and compares golden files.
package tutorialtest

import (
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Update rewrites golden files instead of comparing them.
var Update = flag.Bool("update", false, "rewrite the tutorial golden files")

var (
	portRE  = regexp.MustCompile(`127\.0\.0\.1:\d+`)
	driveRE = regexp.MustCompile(`[A-Za-z]:\\`)
)

// SpecPath is the absolute path of testdata/specs/petstore3.json, found by
// walking up from the test's directory to go.mod.
func SpecPath(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, "testdata", "specs", "petstore3.json")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the test directory")
		}
		dir = parent
	}
}

// Upstream starts a fake API on loopback and returns its URL.
func Upstream(t testing.TB, h http.Handler) string {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts.URL
}

func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// Golden compares got with the file at path, ignoring CRLF. With -update it
// writes got instead.
func Golden(t testing.TB, path, got string) {
	t.Helper()
	got = lf(got)
	if *Update {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(path) // #nosec G304 -- the test's own golden path
	if err != nil {
		t.Fatalf("reading golden %s (run with -update to create it): %v", path, err)
	}
	if want := lf(string(b)); want != got {
		t.Errorf("%s differs (run with -update to accept)\n--- golden\n%s\n--- got\n%s", path, want, got)
	}
}

// Normalize replaces the loopback port, which changes every run.
func Normalize(s string) string { return portRE.ReplaceAllString(s, "127.0.0.1:PORT") }

// CheckPortable fails if golden text would differ between machines: a CR, a
// loopback port or a Windows drive path.
func CheckPortable(t testing.TB, golden string) {
	t.Helper()
	if strings.Contains(golden, "\r") {
		t.Errorf("golden text has a carriage return")
	}
	if portRE.MatchString(golden) {
		t.Errorf("golden text has a loopback port: %q", portRE.FindString(golden))
	}
	if driveRE.MatchString(golden) {
		t.Errorf("golden text has a drive path: %q", driveRE.FindString(golden))
	}
}
