package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	core "github.com/swayam5342/plugit-core"
)

// TestMain runs the parse-child hook first. core.Load parses the spec in a
// child process: the test binary run again. Without this, the child would
// run your tests instead of parsing.
func TestMain(m *testing.M) {
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	os.Exit(m.Run())
}

// fakeAPI is an upstream you control, so no test touches the real API.
func fakeAPI(t *testing.T, requests *[]string) string {
	t.Helper()
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"Rex","status":"available"}`))
	}))
	t.Cleanup(up.Close)
	return up.URL
}

func TestGetPet(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123") // an obvious fake
	var requests []string
	up := fakeAPI(t, &requests)
	// The test upstream is on loopback, so private addresses must be allowed here.
	srv, err := newServer(t.Context(), "petstore3.json", up, core.NetworkOptions{AllowPrivate: true}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	res, err := srv.Invoke(t.Context(), "get_pet", map[string]any{"petId": 1}, core.InvokeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Text, `"Rex"`) {
		t.Errorf("result = %s, want it to contain Rex", res.Text)
	}
	if len(requests) != 1 || requests[0] != "GET /pet/1" {
		t.Errorf("upstream requests = %v, want [GET /pet/1]", requests)
	}
}

func TestAddPetNeedsConfirmation(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	var requests []string
	up := fakeAPI(t, &requests)
	srv, err := newServer(t.Context(), "petstore3.json", up, core.NetworkOptions{AllowPrivate: true}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	// A refused call is an error, and it never reaches the upstream.
	args := map[string]any{"name": "Rex", "photoUrls": []any{}}
	if res, err := srv.Invoke(t.Context(), "add_pet", args, core.InvokeOptions{}); err == nil {
		t.Errorf("add_pet ran without confirmation: %s", res.Text)
	}
	if len(requests) != 0 {
		t.Fatalf("upstream got %v before confirmation", requests)
	}
	// Confirmed: true is your program saying its user said yes.
	if _, err := srv.Invoke(t.Context(), "add_pet", args, core.InvokeOptions{Confirmed: true}); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || requests[0] != "POST /pet" {
		t.Errorf("upstream requests = %v, want [POST /pet]", requests)
	}
}
