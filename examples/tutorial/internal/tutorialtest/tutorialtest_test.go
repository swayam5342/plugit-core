package tutorialtest

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeTB records failures instead of ending the real test.
type fakeTB struct {
	testing.TB
	failed bool
}

func (f *fakeTB) Helper()               {}
func (f *fakeTB) Errorf(string, ...any) { f.failed = true }
func (f *fakeTB) Fatalf(string, ...any) { f.failed = true }
func (f *fakeTB) Error(...any)          { f.failed = true }
func (f *fakeTB) Fatal(...any)          { f.failed = true }

func TestGoldenIgnoresCRLF(t *testing.T) {
	p := filepath.Join(t.TempDir(), "g.txt")
	if err := os.WriteFile(p, []byte("a\r\nb\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f := &fakeTB{}
	Golden(f, p, "a\nb\n")
	if f.failed {
		t.Error("CRLF golden did not match LF output")
	}
	Golden(f, p, "a\nc\n")
	if !f.failed {
		t.Error("a different output matched")
	}
}

func TestNormalizePort(t *testing.T) {
	if got, want := Normalize("http://127.0.0.1:53211/mcp"), "http://127.0.0.1:PORT/mcp"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCheckPortableRejects(t *testing.T) {
	for _, bad := range []string{"x\r\n", "127.0.0.1:8080", `C:\tmp\a`} {
		f := &fakeTB{}
		CheckPortable(f, bad)
		if !f.failed {
			t.Errorf("%q passed", bad)
		}
	}
	f := &fakeTB{}
	CheckPortable(f, "127.0.0.1:PORT")
	if f.failed {
		t.Error("127.0.0.1:PORT was rejected")
	}
}
