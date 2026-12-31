package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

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

// varies is what differs between runs: the time and the duration.
var varies = regexp.MustCompile(`"time":"[^"]*"|"ms":\d+`)

// Server.Invoke isn't recorded, so the test makes its calls as an MCP client.
func TestOutput(t *testing.T) {
	up := exampletest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/pets/7" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"no such pet"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"7","name":"Rex"}`))
	}))
	var calls, stderr bytes.Buffer
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- run(t.Context(), "pets.json", up, core.NetworkOptions{AllowPrivate: true}, &calls, inR, outW, &stderr)
	}()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	s, err := client.Connect(t.Context(), &mcp.IOTransport{Reader: outR, Writer: inW}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []map[string]any{{"id": "7"}, {"id": "8"}, {}} {
		if _, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_pet", Arguments: args}); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if stderr.Len() > 0 {
		t.Errorf("stderr: %s", &stderr)
	}
	got := varies.ReplaceAllStringFunc(calls.String(), func(m string) string {
		if m[1] == 't' {
			return `"time":"2026-01-02T03:04:05Z"`
		}
		return `"ms":12`
	})
	exampletest.Golden(t, "output.txt", got)
}
