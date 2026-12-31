package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/examples/tutorial/internal/tutorialtest"
)

// TestSiteDemo generates the data behind the landing page's before/after demo:
// for every tool the server lists, its spec operation (trimmed) and what the model gets.
func TestSiteDemo(t *testing.T) {
	raw, err := os.ReadFile(tutorialtest.SpecPath(t))
	if err != nil {
		t.Fatal(err)
	}
	type operation struct {
		Summary     string          `json:"summary"`
		OperationID string          `json:"operationId"`
		Parameters  json.RawMessage `json:"parameters,omitempty"`
		RequestBody json.RawMessage `json:"requestBody,omitempty"`
	}
	var doc struct {
		Paths map[string]map[string]operation `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}

	var summary bytes.Buffer
	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t),
		tutorialtest.Upstream(t, http.NotFoundHandler()),
		core.NetworkOptions{AllowPrivate: true}, &summary)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	type tool struct {
		Name        string          `json:"name"`
		Badge       string          `json:"badge"`
		Target      string          `json:"target"`
		Operation   operation       `json:"operation"`
		Description string          `json:"description"`
		InputSchema json.RawMessage `json:"inputSchema"`
	}
	var out struct {
		Selected string `json:"selected"`
		Tools    []tool `json:"tools"`
	}
	out.Selected = "getPetById"
	found := false
	for _, mt := range srv.Tools() {
		badge, target := core.Describe(mt)
		op, ok := doc.Paths[target][strings.ToLower(badge)]
		if !ok {
			t.Fatalf("spec has no %s %s for tool %s", badge, target, mt.Name)
		}
		out.Tools = append(out.Tools, tool{mt.Name, badge, target, op, mt.Description, core.InputSchema(mt, nil)})
		found = found || mt.Name == out.Selected
	}
	if !found {
		t.Fatalf("server lists no %s tool", out.Selected)
	}
	// The hero above the demo shows the summary, so list the tools in its order.
	line := func(x tool) int {
		i := strings.Index(summary.String(), "serving "+x.Name+":")
		if i < 0 {
			t.Fatalf("summary has no line for %s", x.Name)
		}
		return i
	}
	slices.SortFunc(out.Tools, func(a, b tool) int { return cmp.Compare(line(a), line(b)) })
	got, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	tutorialtest.Golden(t, "../../../site/src/data/petstore-demo.json", string(got)+"\n")
}
