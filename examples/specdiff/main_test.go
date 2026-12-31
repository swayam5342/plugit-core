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
	if err := run(t.Context(), "old.json", "new.json", &stdout); !errors.Is(err, errChanged) {
		t.Errorf("err = %v, want errChanged", err)
	}
	exampletest.Golden(t, "output.txt", stdout.String())
}

func TestSameSpec(t *testing.T) {
	var stdout bytes.Buffer
	if err := run(t.Context(), "old.json", "old.json", &stdout); err != nil || stdout.String() != "no changes\n" {
		t.Errorf("run = %v, printed %q", err, &stdout)
	}
}

func TestHARRefused(t *testing.T) {
	const har = "../har/petshop.har"
	var stdout bytes.Buffer
	if err := run(t.Context(), har, har, &stdout); err == nil || !strings.Contains(err.Error(), "HAR capture") {
		t.Errorf("run = %v, printed %q, want a HAR error", err, &stdout)
	}
}
