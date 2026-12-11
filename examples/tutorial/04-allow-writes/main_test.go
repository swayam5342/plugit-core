package main

import (
	"bytes"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"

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

// recorder is a fake upstream that remembers each request line.
type recorder struct {
	mu   sync.Mutex
	reqs []string
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.reqs = append(r.reqs, req.Method+" "+req.URL.Path)
	r.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"id":7,"name":"Rex","status":"available"}`))
}

func (r *recorder) requests() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.reqs...)
}

func newTestServer(t *testing.T, up *recorder, stderr *bytes.Buffer) *core.Server {
	t.Helper()
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t), tutorialtest.Upstream(t, up),
		core.NetworkOptions{AllowPrivate: true}, stderr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

// show renders one Invoke outcome: the error if there is one, else the result text.
func show(res core.CallResult, err error) string {
	if err != nil {
		return "refused: " + err.Error()
	}
	return res.Text
}

var addPetArgs = map[string]any{"name": "Rex", "photoUrls": []any{}}

func TestOutput(t *testing.T) {
	up := &recorder{}
	var stderr bytes.Buffer
	srv := newTestServer(t, up, &stderr)
	ctx := t.Context()
	var out strings.Builder
	out.WriteString(stderr.String())

	step := func(label, tool string, args map[string]any, opts core.InvokeOptions, wantReqs int) {
		t.Helper()
		before := len(up.requests())
		res, err := srv.Invoke(ctx, tool, args, opts)
		if err == nil && !res.IsError && wantReqs == 0 {
			t.Fatalf("%s: was not refused: %s", label, res.Text)
		}
		if got := len(up.requests()) - before; got != wantReqs {
			t.Fatalf("%s: upstream got %d requests, want %d", label, got, wantReqs)
		}
		out.WriteString("--- " + label + " ->\n" + show(res, err) + "\n")
	}
	step("add_pet, not confirmed", "add_pet", addPetArgs, core.InvokeOptions{}, 0)
	step("add_pet, confirmed", "add_pet", addPetArgs, core.InvokeOptions{Confirmed: true}, 1)
	step("delete_pet, confirmed", "delete_pet", map[string]any{"petId": 1}, core.InvokeOptions{Confirmed: true}, 0)

	if reqs := up.requests(); len(reqs) != 1 || reqs[0] != "POST /pet" {
		t.Errorf("upstream requests = %v, want [POST /pet]", reqs)
	}
	got := out.String()
	tutorialtest.Golden(t, "output.txt", got)
	tutorialtest.CheckPortable(t, got)
	if strings.Contains(got, "test-token-123") {
		t.Error("the token leaked into the output")
	}
}

func TestDenyBeatsConfirm(t *testing.T) {
	up := &recorder{}
	srv := newTestServer(t, up, &bytes.Buffer{})
	for _, opts := range []core.InvokeOptions{{}, {Confirmed: true}} {
		res, err := srv.Invoke(t.Context(), "delete_pet", map[string]any{"petId": 1}, opts)
		if err == nil && !res.IsError {
			t.Errorf("delete_pet ran with %+v: %s", opts, res.Text)
		}
	}
	if reqs := up.requests(); len(reqs) != 0 {
		t.Errorf("upstream got %v, want nothing", reqs)
	}
	for _, tool := range srv.Tools() {
		if tool.Name == "delete_pet" {
			t.Error("delete_pet is listed to the model")
		}
	}
}
