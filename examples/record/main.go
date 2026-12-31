// Example record: keep a log of every tool call, one JSON line each.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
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
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: record SPEC ENDPOINT LOGFILE")
		os.Exit(2)
	}
	if err := logTo(os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, "record:", err)
		os.Exit(1)
	}
}

// logTo serves one MCP session on stdin and stdout, and appends its calls to
// the file at path.
func logTo(path string) error {
	// Only you can read it: calls can carry personal data.
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) // #nosec G304 G703 -- the path you passed
	if err != nil {
		return err
	}
	// The zero NetworkOptions is the safe default: no private addresses.
	err = run(context.Background(), os.Args[1], os.Args[2], core.NetworkOptions{}, f, os.Stdin, os.Stdout, os.Stderr)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// run builds the server, then serves one MCP session on stdin and stdout.
func run(ctx context.Context, spec, endpoint string, network core.NetworkOptions, calls io.Writer, stdin io.Reader, stdout, stderr io.Writer) error {
	data, _, err := core.FetchSpec(ctx, spec, network)
	if err != nil {
		return fmt.Errorf("fetching spec: %w", err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{})
	if err != nil {
		return fmt.Errorf("loading spec: %w", err)
	}
	sel, err := core.Select(res.Manifest, core.Selection{Safety: []string{"read-only"}}, "")
	if err != nil {
		return fmt.Errorf("selecting tools: %w", err)
	}
	srv, err := core.NewServer(ctx, core.ServerConfig{
		Name: "pets", Version: "0.1.0",
		Manifest: res.Manifest, Selected: sel,
		Endpoint: endpoint, Network: network,
		API:      "pets", // names this server in each record
		Recorder: &jsonLines{w: calls, stderr: stderr},
		LogArgs:  "redacted", // the default; "none" leaves the arguments out
	})
	if err != nil {
		return fmt.Errorf("creating server: %w", err)
	}
	defer srv.Close()
	return srv.ServeStdio(ctx, stdin, stdout)
}

// jsonLines is a core.Recorder that writes each call as one JSON line.
type jsonLines struct {
	mu     sync.Mutex // calls can finish at the same time
	w      io.Writer
	stderr io.Writer
}

type line struct {
	Time    time.Time       `json:"time"`
	API     string          `json:"api"`
	Tool    string          `json:"tool"`
	Outcome string          `json:"outcome"`
	Code    string          `json:"code,omitempty"`
	MS      int64           `json:"ms"`
	Args    json.RawMessage `json:"args,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// Record gets each call after core has masked its credentials. The call waits for it, so
// send records anywhere slower than a local file from a goroutine of your own.
func (j *jsonLines) Record(c core.CallRecord) {
	b, err := json.Marshal(line{c.Time, c.API, c.Tool, c.Outcome, c.Code, c.Duration.Milliseconds(), c.Args, c.Error})
	if err == nil {
		j.mu.Lock()
		defer j.mu.Unlock()
		_, err = j.w.Write(append(b, '\n'))
	}
	if err != nil {
		fmt.Fprintln(j.stderr, "recording a call:", err)
	}
}
