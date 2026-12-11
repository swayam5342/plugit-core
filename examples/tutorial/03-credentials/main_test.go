package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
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

// recorder is a fake upstream that remembers its last request.
type recorder struct {
	mu   sync.Mutex
	n    int
	last *http.Request
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	r.n++
	r.last = req.Clone(context.Background())
	r.mu.Unlock()
	if req.URL.Path == "/pet/findByStatus" {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"name":"Rex","status":"available"}]`))
		return
	}
	http.NotFound(w, req)
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.n
}

func newTestServer(t *testing.T, up *recorder, stderr *bytes.Buffer) *core.Server {
	t.Helper()
	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t), tutorialtest.Upstream(t, up),
		core.NetworkOptions{AllowPrivate: true}, stderr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

func TestOutput(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	up := &recorder{}
	var stderr bytes.Buffer
	srv := newTestServer(t, up, &stderr)

	res, err := srv.Invoke(t.Context(), "find_pets", map[string]any{}, core.InvokeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("find_pets failed: %s", res.Text)
	}
	if got := up.last.Header.Get("Authorization"); got != "Bearer test-token-123" {
		t.Errorf("Authorization = %q, want the bearer token", got)
	}
	if got := up.last.URL.Query().Get("status"); got != "available" {
		t.Errorf("status = %q, want the fixed value", got)
	}

	out := stderr.String() + "--- find_pets ->\n" + res.Text + "\n"
	tutorialtest.Golden(t, "output.txt", out)
	tutorialtest.CheckPortable(t, out)
	if strings.Contains(out, "test-token-123") {
		t.Error("the token leaked into the output")
	}
}

func TestFixedParamIsHidden(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	up := &recorder{}
	srv := newTestServer(t, up, &bytes.Buffer{})

	res, err := srv.Invoke(t.Context(), "find_pets", map[string]any{"status": "sold"}, core.InvokeOptions{})
	if err == nil && !res.IsError {
		t.Fatalf("status was accepted from the model: %s", res.Text)
	}
	if n := up.count(); n != 0 {
		t.Errorf("upstream got %d requests, want 0", n)
	}

	for _, tool := range srv.Tools() {
		if tool.Name != "find_pets" {
			continue
		}
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(core.InputSchema(tool, []string{"status"}), &schema); err != nil {
			t.Fatal(err)
		}
		if _, ok := schema.Properties["status"]; ok {
			t.Error("status is in find_pets's input schema")
		}
		return
	}
	t.Fatal("find_pets not served")
}

func TestMissingToken(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "")
	up := &recorder{}
	var stderr bytes.Buffer
	srv, err := newServer(t.Context(), tutorialtest.SpecPath(t), tutorialtest.Upstream(t, up),
		core.NetworkOptions{AllowPrivate: true}, &stderr)
	if err == nil {
		defer func() { _ = srv.Close() }()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		_, err = srv.Invoke(ctx, "find_pets", map[string]any{}, core.InvokeOptions{})
	}
	if err == nil || !strings.Contains(err.Error(), "PETSTORE_TOKEN") {
		t.Fatalf("err = %v, want one naming PETSTORE_TOKEN", err)
	}
	if n := up.count(); n != 0 {
		t.Errorf("upstream got %d requests without a token", n)
	}
}
