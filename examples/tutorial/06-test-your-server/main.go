// Step 4: allow writes, safely: confirmation for writes, and a tool that is always refused.
package main

import (
	"context"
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
		fmt.Fprintln(os.Stderr, "usage: allow-writes SPEC ENDPOINT")
		os.Exit(2)
	}
	// The zero NetworkOptions is the safe default: no private addresses.
	err := run(context.Background(), os.Args[1], os.Args[2], core.NetworkOptions{}, os.Stdin, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "allow-writes:", err)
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

// run builds the server, then serves one MCP session on stdin and stdout.
func run(ctx context.Context, spec, endpoint string, network core.NetworkOptions, stdin io.Reader, stdout, stderr io.Writer) error {
	srv, err := newServer(ctx, spec, endpoint, network, stderr)
	if err != nil {
		return err
	}
	defer srv.Close()
	return srv.ServeStdio(ctx, stdin, stdout)
}

// newServer turns a spec (a file or an http(s) URL) into a server of chosen tools, writes included, that sends a credential.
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
	// A Policy can only tighten the mode: PolicyDeny refuses a tool in every mode.
	choices := map[model.OpKey]core.Override{
		model.NewOpKey("GET", "/pet/{petId}"):      {Name: "get_pet", Description: "Look up one pet by its ID."},
		model.NewOpKey("GET", "/pet/findByStatus"): {Name: "find_pets"},
		model.NewOpKey("GET", "/store/inventory"):  {},
		model.NewOpKey("POST", "/pet"):             {Name: "add_pet"},
		model.NewOpKey("DELETE", "/pet/{petId}"):   {Name: "delete_pet", Policy: core.PolicyDeny},
	}
	sel, err := core.Select(res.Manifest, core.Selection{Tools: choices}, "")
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
		// Decide is what the server will do with a call to this tool, and why.
		d, why := core.Decide(t.Safety, mode, choices[t.Key].Policy)
		if why != "" {
			fmt.Fprintf(stderr, "%s: %s (%s)\n", t.Name, d, why)
		} else {
			fmt.Fprintf(stderr, "%s: %s\n", t.Name, d)
		}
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
		Fixed: fixed,
		// confirm-writes asks before each write. Confirmation uses MCP elicitation;
		// a client without it is treated as answering no. If your program asks its
		// own user, call Server.Invoke with InvokeOptions{Confirmed: true} instead.
		Mode:    mode,
		Network: network,
	})
	if err != nil {
		return nil, fmt.Errorf("creating server: %w", err)
	}
	return srv, nil
}

// mode is the policy mode of the server.
const mode = core.ModeConfirmWrites
