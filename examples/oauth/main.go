// Example oauth: sign a user in with the OAuth device flow, then serve the
// API's read-only tools with that user's access token.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	core "github.com/swayam5342/plugit-core"
)

func main() {
	// Load parses the spec in a child process: this program, run again.
	// The hook must come first, before flags, logging or any stdin/stdout use.
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: oauth SPEC ENDPOINT")
		os.Exit(2)
	}
	cfg := core.OAuthConfig{
		Flow:         "device_code",
		DeviceURL:    os.Getenv("OAUTH_DEVICE_URL"),
		TokenURL:     os.Getenv("OAUTH_TOKEN_URL"),
		ClientID:     os.Getenv("OAUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("OAUTH_CLIENT_SECRET"), // empty for a public client
		Scopes:       strings.Fields(os.Getenv("OAUTH_SCOPES")),
	}
	if err := run(context.Background(), os.Args[1], os.Args[2], cfg, os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "oauth:", err)
		os.Exit(1)
	}
}

// run signs in, then serves one MCP session on stdin and stdout.
func run(ctx context.Context, spec, endpoint string, cfg core.OAuthConfig, stdin io.Reader, stdout, stderr io.Writer) error {
	srv, err := newServer(ctx, spec, endpoint, cfg, nil, stderr)
	if err != nil {
		return err
	}
	defer srv.Close()
	return srv.ServeStdio(ctx, stdin, stdout)
}

// newServer signs the user in and builds a server that calls the API as them.
// sleep waits between polls; nil really sleeps.
func newServer(ctx context.Context, spec, endpoint string, cfg core.OAuthConfig, sleep func(context.Context, time.Duration) error, stderr io.Writer) (*core.Server, error) {
	data, _, err := core.FetchSpec(ctx, spec, cfg.Network)
	if err != nil {
		return nil, fmt.Errorf("fetching spec: %w", err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{})
	if err != nil {
		return nil, fmt.Errorf("loading spec: %w", err)
	}
	sel, err := core.Select(res.Manifest, core.Selection{Safety: []string{"read-only"}}, "")
	if err != nil {
		return nil, fmt.Errorf("selecting tools: %w", err)
	}

	token, err := signIn(ctx, cfg, sleep, stderr)
	if err != nil {
		return nil, fmt.Errorf("signing in: %w", err)
	}
	cfg.Store = &memoryStore{token: token}

	srv, err := core.NewServer(ctx, core.ServerConfig{
		Name: "pets", Version: "0.1.0",
		Manifest: res.Manifest, Selected: sel,
		Endpoint:    endpoint, // the access token goes only to this origin
		Credentials: core.OAuthCredentials(cfg),
		Network:     cfg.Network,
	})
	if err != nil {
		return nil, fmt.Errorf("creating server: %w", err)
	}
	for _, t := range srv.Tools() {
		badge, target := core.Describe(t)
		fmt.Fprintf(stderr, "serving %s: %s %s\n", t.Name, badge, target)
	}
	return srv, nil
}

// signIn shows the user a code, waits until they approve it in a browser, and
// returns their refresh token.
func signIn(ctx context.Context, cfg core.OAuthConfig, sleep func(context.Context, time.Duration) error, stderr io.Writer) (string, error) {
	d, err := core.StartDeviceSignIn(ctx, cfg)
	if err != nil {
		return "", err
	}
	// stdout belongs to MCP, so the code goes to stderr too.
	fmt.Fprintf(stderr, "open %s and enter the code %s\n", d.VerificationURI, d.UserCode)
	token, err := d.Wait(ctx, sleep)
	if err != nil {
		return "", err
	}
	if token == "" {
		return "", fmt.Errorf("the server gave no refresh token: it may need a scope such as offline_access")
	}
	fmt.Fprintln(stderr, "signed in")
	return token, nil
}

// memoryStore keeps the refresh token until the program ends.
//
// shortcut: the user signs in on every start; to remember them, keep the token
// in the OS keychain and hold a lock across processes for all of Refresh.
type memoryStore struct {
	mu    sync.Mutex
	token string
}

// Refresh swaps the token for the next one. A refresh token may work only
// once, so nothing else may use it meanwhile.
func (s *memoryStore) Refresh(_ context.Context, fn func(string) (string, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next, err := fn(s.token)
	if err != nil {
		return err
	}
	s.token = next
	return nil
}
