package main

import (
	"bytes"
	"context"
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

// syncBuf is a stderr that the test reads while run writes it.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func upstream(t *testing.T) string {
	return tutorialtest.Upstream(t, http.NotFoundHandler())
}

// post sends an MCP initialize request, with a bearer token if one is given.
func post(t *testing.T, url, token string) int {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestOutput(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	t.Setenv("PETSTORE_MCP_TOKEN", "test-mcp-token-123")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var stderr syncBuf
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, tutorialtest.SpecPath(t), upstream(t), "127.0.0.1:0", core.NetworkOptions{AllowPrivate: true}, &stderr)
	}()

	// Wait for the ready line, which holds the URL.
	var url string
	deadline := time.After(10 * time.Second)
	for url == "" {
		for _, line := range strings.Split(stderr.String(), "\n") {
			if u, ok := strings.CutPrefix(line, "listening on "); ok {
				url = u
			}
		}
		select {
		case err := <-done:
			t.Fatalf("run returned before listening: %v", err)
		case <-deadline:
			t.Fatal("no listening line within 10s")
		case <-time.After(20 * time.Millisecond):
		}
	}
	if !strings.HasPrefix(url, "http://127.0.0.1:") || !strings.HasSuffix(url, "/mcp") {
		t.Fatalf("url = %q, want http://127.0.0.1:<port>/mcp", url)
	}

	if got := post(t, url, ""); got != http.StatusUnauthorized {
		t.Errorf("no token: status %d, want 401", got)
	}
	if got := post(t, url, "wrong-token"); got != http.StatusUnauthorized {
		t.Errorf("wrong token: status %d, want 401", got)
	}
	if got := post(t, url, "test-mcp-token-123"); got != http.StatusOK {
		t.Errorf("right token: status %d, want 200", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("run on shutdown = %v, want nil: a clean shutdown", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return after cancel")
	}

	out := tutorialtest.Normalize(stderr.String())
	tutorialtest.Golden(t, "output.txt", out)
	tutorialtest.CheckPortable(t, out)
	for _, secret := range []string{"test-token-123", "test-mcp-token-123"} {
		if strings.Contains(out, secret) {
			t.Errorf("%s leaked into the output", secret)
		}
	}
}

func TestRefusesWithoutToken(t *testing.T) {
	t.Setenv("PETSTORE_TOKEN", "test-token-123")
	t.Setenv("PETSTORE_MCP_TOKEN", "")
	var stderr syncBuf
	err := run(t.Context(), tutorialtest.SpecPath(t), upstream(t), "127.0.0.1:0", core.NetworkOptions{AllowPrivate: true}, &stderr)
	if err == nil || !strings.Contains(err.Error(), "PETSTORE_MCP_TOKEN") {
		t.Fatalf("err = %v, want one naming PETSTORE_MCP_TOKEN", err)
	}
	if strings.Contains(stderr.String(), "listening") {
		t.Error("it listened without a token")
	}
}
