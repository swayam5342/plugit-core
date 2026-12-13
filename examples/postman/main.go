// Example postman: serve a Postman collection's GET requests as MCP tools.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	core "github.com/swayam5342/plugit-core"
)

func main() {
	// Load parses the collection in a child process: this program, run again.
	// The hook must come first, before flags, logging or any stdin/stdout use.
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: postman COLLECTION ENDPOINT")
		os.Exit(2)
	}
	// The zero NetworkOptions is the safe default: no private addresses.
	err := run(context.Background(), os.Args[1], os.Args[2], core.NetworkOptions{}, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "postman:", err)
		os.Exit(1)
	}
}

// run builds the server, then serves one MCP session on stdin and stdout.
func run(ctx context.Context, spec, endpoint string, network core.NetworkOptions, stdin io.Reader, stdout, stderr io.Writer) error {
	srv, err := newServer(ctx, spec, endpoint, network, stderr)
	if err != nil {
		return err
	}
	defer srv.Close()
	return srv.ServeStdio(ctx, stdin, stdout)
}

// newServer turns a Postman collection into a server of its GET requests.
func newServer(ctx context.Context, spec, endpoint string, network core.NetworkOptions, stderr io.Writer) (*core.Server, error) {
	data, _, err := core.FetchSpec(ctx, spec, network)
	if err != nil {
		return nil, fmt.Errorf("fetching collection: %w", err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{Format: "postman"})
	if err != nil {
		return nil, fmt.Errorf("loading collection: %w", err)
	}
	// The collection's base URL variables are only suggestions: the endpoint
	// you pass is the one the server calls.
	fmt.Fprintf(stderr, "the collection suggests %v\n", res.Manifest.Endpoints)
	// Top-level folders become tags. Keep the Pets folder's GET requests.
	sel, err := core.Select(res.Manifest, core.Selection{IncludeTags: []string{"Pets"}, Methods: []string{"GET"}}, "")
	if err != nil {
		return nil, fmt.Errorf("selecting tools: %w", err)
	}
	for _, t := range sel.Tools() {
		badge, target := core.Describe(t)
		// stdout belongs to MCP: say what you serve on stderr
		fmt.Fprintf(stderr, "serving %s: %s %s\n", t.Name, badge, target)
	}
	srv, err := core.NewServer(ctx, core.ServerConfig{
		Name: "pets", Version: "0.1.0",
		Manifest: res.Manifest, Selected: sel,
		Endpoint: endpoint, // the collection's {{baseUrl}}; credentials go only to its origin
		Network:  network,
	})
	if err != nil {
		return nil, fmt.Errorf("creating server: %w", err)
	}
	return srv, nil
}
