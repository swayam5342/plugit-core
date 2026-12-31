package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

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

// The fake upstream is the authorization server and the API in one.
func TestOutput(t *testing.T) {
	var log []string // what the authorization server and the API saw
	polls := 0
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, status int, body string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
	mux.HandleFunc("POST /device", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, 200, `{"device_code":"device-test-1","user_code":"WDJB-MJHT","verification_uri":"https://login.example.test/device","expires_in":600,"interval":5}`)
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		grant := r.FormValue("grant_type")
		log = append(log, "token request: "+grant[strings.LastIndex(grant, ":")+1:])
		if polls++; polls == 1 {
			reply(w, 400, `{"error":"authorization_pending"}`)
			return
		}
		reply(w, 200, fmt.Sprintf(`{"access_token":"access-test-%d","token_type":"Bearer","expires_in":3600,"refresh_token":"refresh-test-%d"}`, polls, polls))
	})
	mux.HandleFunc("GET /pets/{id}", func(w http.ResponseWriter, r *http.Request) {
		log = append(log, "api request: "+r.Method+" "+r.URL.Path+", Authorization: "+r.Header.Get("Authorization"))
		reply(w, 200, `{"id":"7","name":"Rex","you_sent":"`+r.Header.Get("Authorization")+`"}`)
	})
	up := exampletest.Upstream(t, mux)

	var stderr bytes.Buffer
	cfg := core.OAuthConfig{Flow: "device_code", DeviceURL: up + "/device", TokenURL: up + "/token", ClientID: "pets-cli",
		Network: core.NetworkOptions{AllowPrivate: true}}
	noSleep := func(context.Context, time.Duration) error { return nil }
	srv, err := newServer(t.Context(), "pets.json", up, cfg, noSleep, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	var res core.CallResult
	for range 2 { // the second call uses the cached access token
		if res, err = srv.Invoke(t.Context(), "get_pet", map[string]any{"id": "7"}, core.InvokeOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	out := stderr.String() + "--- two get_pet calls make these requests\n" + strings.Join(log, "\n") + "\n--- and return\n" + res.Text + "\n"
	exampletest.Golden(t, "output.txt", out)
}
