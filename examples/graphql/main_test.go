package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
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
	var sent []byte // the one request body the upstream got
	up := exampletest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"user":{"id":"1","name":"Ada","role":"ADMIN"}}}`))
	}))
	var stderr bytes.Buffer
	srv, err := newServer(t.Context(), "schema.graphql", up, core.NetworkOptions{AllowPrivate: true}, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	res, err := srv.Invoke(t.Context(), "user", map[string]any{"id": "1"}, core.InvokeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// The body is the fixed document plus the model's variables.
	var body struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if err := json.Unmarshal(sent, &body); err != nil {
		t.Fatalf("upstream body %q: %v", sent, err)
	}
	vars, _ := json.Marshal(body.Variables)
	out := stderr.String() +
		"--- user {\"id\": \"1\"} sends\n" + body.Query + "\nvariables: " + string(vars) + "\n" +
		"--- and returns\n" + res.Text + "\n"
	exampletest.Golden(t, "output.txt", out)
}
