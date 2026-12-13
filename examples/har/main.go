// Example har: serve the API calls in a browser capture (HAR) as MCP tools.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	core "github.com/swayam5342/plugit-core"
)

func main() {
	// Load parses the capture in a child process: this program, run again.
	// The hook must come first, before flags, logging or any stdin/stdout use.
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: har CAPTURE ENDPOINT")
		os.Exit(2)
	}
	// The server calls the same endpoint the capture was scrubbed for.
	// The zero NetworkOptions is the safe default: no private addresses.
	err := run(context.Background(), os.Args[1], os.Args[2], os.Args[2], core.NetworkOptions{}, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "har:", err)
		os.Exit(1)
	}
}

// run builds the server, then serves one MCP session on stdin and stdout.
func run(ctx context.Context, spec, captured, endpoint string, network core.NetworkOptions, stdin io.Reader, stdout, stderr io.Writer) error {
	srv, err := newServer(ctx, spec, captured, endpoint, network, stderr)
	if err != nil {
		return err
	}
	defer srv.Close()
	return srv.ServeStdio(ctx, stdin, stdout)
}

// newServer turns a HAR capture into a server of the read-only calls it saw
// under captured, an endpoint as the capture recorded it. The server calls
// endpoint, which can differ: a staging copy, or a test's fake.
func newServer(ctx context.Context, spec, captured, endpoint string, network core.NetworkOptions, stderr io.Writer) (*core.Server, error) {
	// Captures run large: raise FetchSpec's cap from the 20 MiB spec default
	// to the HAR one. It is FetchSpec's cap only, so the server ignores it.
	network.MaxSpecBytes = core.MaxSpecBytes(spec, "har")
	data, _, err := core.FetchSpec(ctx, spec, network)
	if err != nil {
		return nil, fmt.Errorf("fetching capture: %w", err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{
		Format: "har",
		// Only calls under this endpoint become tools. The capture is scrubbed
		// for it: no captured value (header, cookie, query, body, response)
		// survives. "" would survey the capture's origins and make no tools.
		Endpoint: captured,
	})
	if err != nil {
		return nil, fmt.Errorf("loading capture: %w", err)
	}
	// Advice is for the person running this, never for the model.
	for _, a := range res.Advice {
		fmt.Fprintln(stderr, "advice:", a)
	}
	// The snapshot is the scrubbed shapes document: save it, not the capture.
	shapes, err := core.ReadHARShapes(res.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("reading shapes: %w", err)
	}
	fmt.Fprintf(stderr, "shapes: templating v%d, params %v\n", shapes.Templating, shapes.Params)
	sel, err := core.Select(res.Manifest, core.Selection{Safety: []string{"read-only"}}, "")
	if err != nil {
		return nil, fmt.Errorf("selecting tools: %w", err)
	}
	for _, t := range sel.Tools() {
		badge, target := core.Describe(t)
		// stdout belongs to MCP: say what you serve on stderr
		fmt.Fprintf(stderr, "serving %s: %s %s\n", t.Name, badge, target)
	}
	srv, err := core.NewServer(ctx, core.ServerConfig{
		Name: "petshop", Version: "0.1.0",
		Manifest: res.Manifest, Selected: sel,
		Endpoint: endpoint, // credentials go only to this origin
		Network:  network,
	})
	if err != nil {
		return nil, fmt.Errorf("creating server: %w", err)
	}
	return srv, nil
}
