// Package exampletest is the small test kit the examples share: it starts
// fake upstreams and compares golden files. It is a copy of the tutorial's
// kit, which Go's internal rule keeps out of reach of examples/*.
package exampletest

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
var Update = flag.Bool("update", false, "rewrite the examples' golden files")

var (
	portRE  = regexp.MustCompile(`127\.0\.0\.1:\d+`)
	driveRE = regexp.MustCompile(`[A-Za-z]:\\`)
)

// Upstream starts a fake API on loopback and returns its URL.
func Upstream(t testing.TB, h http.Handler) string {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts.URL
}

func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// Golden compares got with the file at path, ignoring CRLF. With -update it
// writes got instead. It also fails if got would differ between machines.
func Golden(t testing.TB, path, got string) {
	t.Helper()
	got = lf(got)
	if portRE.MatchString(got) {
		t.Errorf("golden text has a loopback port: %q", portRE.FindString(got))
	}
	if driveRE.MatchString(got) {
		t.Errorf("golden text has a drive path: %q", driveRE.FindString(got))
	}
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
