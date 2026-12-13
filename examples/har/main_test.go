package main

import (
	"bytes"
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

// captured is the API's endpoint as petshop.har recorded it.
const captured = "https://petstore.example.test/api/v3"

func TestOutput(t *testing.T) {
	var got string // the one request the upstream got
	up := exampletest.Upstream(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Method + " " + r.URL.RequestURI()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":7,"name":"Rex","status":"available"}`))
	}))
	var stderr bytes.Buffer
	srv, err := newServer(t.Context(), "petshop.har", captured, up, core.NetworkOptions{AllowPrivate: true}, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	res, err := srv.Invoke(t.Context(), "get_pet_pet_id", map[string]any{"pet_id": "7"}, core.InvokeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out := stderr.String() + "--- get_pet_pet_id {\"pet_id\": \"7\"} sends " + got + "\n--- and returns\n" + res.Text + "\n"
	exampletest.Golden(t, "output.txt", out)
}
