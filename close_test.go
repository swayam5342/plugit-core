package core_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/model"
)

// Close cancels a tool call in flight on either transport, so it never waits
// for a slow upstream. The SDK runs an HTTP session's calls on a context of
// their own, so ending the request alone doesn't reach them.
func TestCloseCancelsToolCall(t *testing.T) {
	for _, transport := range []string{"http", "stdio"} {
		t.Run(transport, func(t *testing.T) {
			started, cancelled := make(chan struct{}), make(chan struct{})
			release := make(chan struct{})
			up := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				close(started)
				select {
				case <-r.Context().Done():
					close(cancelled)
				case <-release:
				}
			}))
			t.Cleanup(up.Close)
			t.Cleanup(func() { close(release) })

			m := load(t)
			sel, err := core.Select(m, core.Selection{Tools: map[model.OpKey]core.Override{model.NewOpKey("GET", "/pet/{petId}"): {}}}, "")
			if err != nil {
				t.Fatal(err)
			}
			srv, err := core.NewServer(t.Context(), core.ServerConfig{Manifest: m, Selected: sel, Endpoint: up.URL,
				Network: core.NetworkOptions{AllowPrivate: true, AllowInsecure: true}})
			if err != nil {
				t.Fatal(err)
			}
			var cs *mcp.ClientSession
			if transport == "stdio" {
				cs, _ = connect(t, srv)
			} else {
				front := httptest.NewServer(srv.Handler())
				t.Cleanup(front.Close)
				cs, err = mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1"}, nil).
					Connect(t.Context(), &mcp.StreamableClientTransport{Endpoint: front.URL, MaxRetries: -1}, nil)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = cs.Close() })
			}
			early := make(chan error, 1)
			go func() {
				_, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "getPetById", Arguments: map[string]any{"petId": 1}})
				early <- err
			}()
			select {
			case <-started:
			case err := <-early:
				t.Fatalf("the call ended before it reached the upstream: %v", err)
			}

			closed := make(chan struct{})
			go func() { _ = srv.Close(); close(closed) }()
			for what, ch := range map[string]chan struct{}{"Close to return": closed, "the upstream call to be cancelled": cancelled} {
				select {
				case <-ch:
				case <-time.After(5 * time.Second):
					t.Errorf("waited 5 s for %s", what)
				}
			}
		})
	}
}
