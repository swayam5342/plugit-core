// Step 5: serve over loopback HTTP, behind a bearer token.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/model"
)

func main() {
	// Load parses the spec in a child process: this program, run again.
	// The hook must come first, before flags, logging or any stdin/stdout use.
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: serve-http SPEC ENDPOINT")
		os.Exit(2)
	}
	// The zero NetworkOptions is the safe default: no private addresses.
	err := run(context.Background(), os.Args[1], os.Args[2], "127.0.0.1:8808", core.NetworkOptions{}, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "serve-http:", err)
		os.Exit(1)
	}
}

// envToken is a CredentialSource: a bearer token from an environment variable.
type envToken string

func (e envToken) Credential(context.Context) (core.Credential, error) {
	tok := os.Getenv(string(e))
	if tok == "" {
		return core.Credential{}, fmt.Errorf("%s is not set", string(e))
	}
	return core.Credential{Type: "bearer", Secret: tok}, nil
}

// run builds the server, then serves MCP over HTTP on a loopback address.
func run(ctx context.Context, spec, endpoint, addr string, network core.NetworkOptions, stderr io.Writer) error {
	// This token guards the MCP server itself. It is not the petstore token.
	token := os.Getenv("PETSTORE_MCP_TOKEN")
	if token == "" {
		return errors.New("PETSTORE_MCP_TOKEN is not set: refusing to serve without a token")
	}
	srv, err := newServer(ctx, spec, endpoint, network, stderr)
	if err != nil {
		return err
	}
	defer srv.Close()
	// Handler serves the same thing with no access control, so auth and TLS in front of it are yours.
	return srv.ServeLoopback(ctx, addr, token, func(url string) {
		fmt.Fprintln(stderr, "listening on", url)
	})
}

// newServer turns a spec (a file or an http(s) URL) into a server of three chosen tools that sends a credential.
func newServer(ctx context.Context, spec, endpoint string, network core.NetworkOptions, stderr io.Writer) (*core.Server, error) {
	data, _, err := core.FetchSpec(ctx, spec, network)
	if err != nil {
		return nil, fmt.Errorf("fetching spec: %w", err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{})
	if err != nil {
		return nil, fmt.Errorf("loading spec: %w", err)
	}
	// Pick tools by operation. A Name or Description overrides the generated one.
	sel, err := core.Select(res.Manifest, core.Selection{Tools: map[model.OpKey]core.Override{
		model.NewOpKey("GET", "/pet/{petId}"):      {Name: "get_pet", Description: "Look up one pet by its ID."},
		model.NewOpKey("GET", "/pet/findByStatus"): {Name: "find_pets"},
		model.NewOpKey("GET", "/store/inventory"):  {},
	}}, "")
	if err != nil {
		return nil, fmt.Errorf("selecting tools: %w", err)
	}
	if missing := sel.Missing(); len(missing) > 0 {
		return nil, fmt.Errorf("not in the spec: %v", missing)
	}
	for _, t := range sel.Tools() {
		badge, target := core.Describe(t)
		// stdout belongs to MCP: say what you serve on stderr
		fmt.Fprintf(stderr, "serving %s: %s %s\n", t.Name, badge, target)
	}
	fmt.Fprintln(stderr, "credential: bearer token from PETSTORE_TOKEN, sent only to the endpoint's origin")
	fixed := []core.Fixed{{Name: "status", In: "query", Value: "available"}}
	var hidden []string // the model never sees fixed params, so they cost it nothing
	for _, f := range fixed {
		hidden = append(hidden, f.Name)
	}
	// Every tool costs the model context: this is the estimate.
	fmt.Fprintf(stderr, "about %s tokens of tool descriptions\n", core.FormatTokens(core.EstimateTokens(sel, hidden)))
	srv, err := core.NewServer(ctx, core.ServerConfig{
		Name: "petstore", Version: "0.1.0",
		Manifest: res.Manifest, Selected: sel,
		Endpoint: endpoint, // credentials go only to this origin
		// NewServer asks the source once and refuses to start if it fails.
		Credentials: envToken("PETSTORE_TOKEN"),
		// Set on every call, hidden from the model: it cannot change it.
		Fixed:   fixed,
		Network: network,
	})
	if err != nil {
		return nil, fmt.Errorf("creating server: %w", err)
	}
	return srv, nil
}
