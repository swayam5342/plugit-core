package main

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/examples/tutorial/internal/tutorialtest"
)

// TestMain runs the parse-child hook first, as main does.
func TestMain(m *testing.M) {
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	os.Exit(m.Run())
}

func TestOutput(t *testing.T) {
	var stderr bytes.Buffer
	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t),
		tutorialtest.Upstream(t, http.NotFoundHandler()),
		core.NetworkOptions{AllowPrivate: true}, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	srv.Close()
	tutorialtest.Golden(t, "output.txt", stderr.String())
	tutorialtest.CheckPortable(t, stderr.String())
}

func TestServeStdioEndsOnEOF(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	err := run(ctx, tutorialtest.SpecPath(t), tutorialtest.Upstream(t, http.NotFoundHandler()),
		core.NetworkOptions{AllowPrivate: true}, strings.NewReader(""), &stdout, &stderr)
	if ctx.Err() != nil {
		t.Fatalf("ServeStdio did not end on EOF within 10s (err %v)", err)
	}
	if err != nil {
		t.Errorf("run returned %v, want nil on EOF", err)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout is for JSON-RPC, got %q", stdout.String())
	}
}
