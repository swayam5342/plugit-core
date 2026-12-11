package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/examples/tutorial/internal/tutorialtest"
)

// TestSiteDemo generates the data behind the landing page's before/after demo:
// one spec operation and the tools the server lists for the whole spec.
func TestSiteDemo(t *testing.T) {
	raw, err := os.ReadFile(tutorialtest.SpecPath(t))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	op, ok := doc.Paths["/pet/{petId}"]["get"]
	if !ok {
		t.Fatal("spec has no GET /pet/{petId}")
	}
	var spec bytes.Buffer
	if err := json.Indent(&spec, op, "", "  "); err != nil {
		t.Fatal(err)
	}

	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t),
		tutorialtest.Upstream(t, http.NotFoundHandler()),
		core.NetworkOptions{AllowPrivate: true}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	type tool struct {
		Name        string          `json:"name"`
		Badge       string          `json:"badge"`
		Target      string          `json:"target"`
		InputSchema json.RawMessage `json:"inputSchema"`
	}
	out := struct {
		Spec  string `json:"spec"`
		Tools []tool `json:"tools"`
	}{Spec: spec.String()}
	for _, mt := range srv.Tools() {
		badge, target := core.Describe(mt)
		out.Tools = append(out.Tools, tool{mt.Name, badge, target, core.InputSchema(mt, nil)})
	}
	got, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	tutorialtest.Golden(t, "../../../site/src/data/petstore-demo.json", string(got)+"\n")
}
