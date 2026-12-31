package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/examples/internal/exampletest"
)

// TestMain runs the parse-child hook first, as main does.
func TestMain(m *testing.M) {
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	os.Exit(m.Run())
}

func TestOutput(t *testing.T) {
	var stdout bytes.Buffer
	err := run(t.Context(), "notes.json", "http://notes.example.test", &stdout)
	if !errors.Is(err, errFindings) {
		t.Errorf("err = %v, want errFindings", err)
	}
	exampletest.Golden(t, "output.txt", stdout.String())
}

// TestHAR checks that a capture's calls are linted: without the endpoint,
// Load makes no tools from one, and every capture would pass.
func TestHAR(t *testing.T) {
	var stdout bytes.Buffer
	if err := run(t.Context(), "../har/petshop.har", "https://petstore.example.test/api/v3", &stdout); err != nil {
		t.Error(err)
	}
	if strings.HasPrefix(stdout.String(), "0 findings, 0 ignored") {
		t.Errorf("printed %q, want findings about the capture's calls", &stdout)
	}
}
