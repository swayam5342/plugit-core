package main

// Plumbing for the docs, not part of the lesson: golden output and drift checks.

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/examples/tutorial/internal/tutorialtest"
)

func TestOutput(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"Rex","status":"available"}`))
	}))
	t.Cleanup(up.Close)
	srv, err := newServer(t.Context(), "petstore3.json", up.URL, core.NetworkOptions{AllowPrivate: true}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	res, err := srv.Invoke(t.Context(), "get_pet", map[string]any{"petId": 1}, core.InvokeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out := "--- get_pet ->\n" + res.Text + "\n"
	tutorialtest.Golden(t, "output.txt", out)
	tutorialtest.CheckPortable(t, out)
}

func TestSpecCopy(t *testing.T) {
	if got, want := read(t, "petstore3.json"), read(t, tutorialtest.SpecPath(t)); !bytes.Equal(got, want) {
		t.Error("petstore3.json differs from testdata/specs/petstore3.json")
	}
}

func TestMainGoMatchesStep4(t *testing.T) {
	if got, want := read(t, "main.go"), read(t, "../04-allow-writes/main.go"); !bytes.Equal(got, want) {
		t.Error("main.go differs from step 4's main.go")
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
