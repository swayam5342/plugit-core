// Example lint: check an API description for problems before you serve it.
// It exits with 1 when it finds an error, so it can guard a CI job.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	core "github.com/swayam5342/plugit-core"
)

func main() {
	// Load parses the spec in a child process: this program, run again.
	// The hook must come first, before flags, logging or any stdin/stdout use.
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: lint SPEC ENDPOINT")
		os.Exit(2)
	}
	if err := run(context.Background(), os.Args[1], os.Args[2], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "lint:", err)
		os.Exit(1)
	}
}

var errFindings = errors.New("the API has problems to fix first")

// run prints every finding, and returns errFindings if one is an error.
func run(ctx context.Context, spec, endpoint string, stdout io.Writer) error {
	data, _, err := core.FetchSpec(ctx, spec, core.NetworkOptions{})
	if err != nil {
		return fmt.Errorf("fetching spec: %w", err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{Endpoint: endpoint})
	if err != nil {
		return fmt.Errorf("loading spec: %w", err)
	}
	findings, ignored := core.Lint(core.LintInput{
		Tools:       res.Manifest.Tools,
		Unsupported: res.Manifest.Unsupported,
		// Lint what you will serve, set up as you will serve it.
		Selection: map[string]core.Selection{"default": {
			Safety: []string{"read-only", "write", "destructive"},
		}},
		Mode:          core.ModeConfirmWrites,
		Endpoint:      endpoint,
		HasCredential: true,
		Ignore:        []string{"L001"}, // a rule you decided doesn't matter here
	})
	failed := false
	for _, f := range findings {
		where := f.Name
		if where == "" {
			where = "the API"
		}
		fmt.Fprintf(stdout, "%-5s %s %s: %s\n", f.Severity, f.Rule, where, f.Message)
		failed = failed || f.Severity == "error"
	}
	fmt.Fprintf(stdout, "%d findings, %d ignored\n", len(findings), ignored)
	if failed {
		return errFindings
	}
	return nil
}
