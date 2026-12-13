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
// one spec operation (trimmed), the tool built from it, and every tool the server lists.
func TestSiteDemo(t *testing.T) {
	raw, err := os.ReadFile(tutorialtest.SpecPath(t))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]struct {
			Summary     string          `json:"summary"`
			OperationID string          `json:"operationId"`
			Parameters  json.RawMessage `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	op, ok := doc.Paths["/pet/{petId}"]["get"]
	if !ok {
		t.Fatal("spec has no GET /pet/{petId}")
	}

	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t),
		tutorialtest.Upstream(t, http.NotFoundHandler()),
		core.NetworkOptions{AllowPrivate: true}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	type listed struct {
		Name   string `json:"name"`
		Badge  string `json:"badge"`
		Target string `json:"target"`
	}
	type detail struct {
		listed
		Description string          `json:"description"`
		InputSchema json.RawMessage `json:"inputSchema"`
	}
	var out struct {
		Operation any      `json:"operation"`
		Tool      *detail  `json:"tool"`
		Tools     []listed `json:"tools"`
	}
	out.Operation = op
	for _, mt := range srv.Tools() {
		badge, target := core.Describe(mt)
		l := listed{mt.Name, badge, target}
		out.Tools = append(out.Tools, l)
		if mt.Name == "getPetById" {
			out.Tool = &detail{l, mt.Description, core.InputSchema(mt, nil)}
		}
	}
	if out.Tool == nil {
		t.Fatal("server lists no getPetById tool")
	}
	got, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	tutorialtest.Golden(t, "../../../site/src/data/petstore-demo.json", string(got)+"\n")
}
