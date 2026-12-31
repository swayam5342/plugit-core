// Example specdiff: say what changed between two versions of an API
// description. It exits with 1 when something did, so a CI job can tell you.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	core "github.com/swayam5342/plugit-core"
	"github.com/swayam5342/plugit-core/model"
)

func main() {
	// Load parses each spec in a child process: this program, run again.
	// The hook must come first, before flags, logging or any stdin/stdout use.
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: specdiff OLD NEW")
		os.Exit(2)
	}
	if err := run(context.Background(), os.Args[1], os.Args[2], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "specdiff:", err)
		os.Exit(1)
	}
}

var errChanged = errors.New("the API changed")

// run prints what changed, and returns errChanged if anything did.
func run(ctx context.Context, oldSpec, newSpec string, stdout io.Writer) error {
	before, err := load(ctx, oldSpec)
	if err != nil {
		return err
	}
	after, err := load(ctx, newSpec)
	if err != nil {
		return err
	}
	d := core.Diff(before, after)
	if d.Empty() {
		fmt.Fprintln(stdout, "no changes")
		return nil
	}
	for _, c := range d.Added {
		fmt.Fprintf(stdout, "added    %s (%s)\n", c.Key, c.New.Safety)
	}
	for _, c := range d.Removed {
		fmt.Fprintf(stdout, "removed  %s\n", c.Key)
	}
	for _, c := range d.Changed {
		fmt.Fprintf(stdout, "changed  %s: %s\n", c.Key, strings.Join(c.What, ", "))
	}
	if d.ServersChanged {
		// Never follow this on its own: your credential goes where Endpoint says.
		fmt.Fprintf(stdout, "servers  %s -> %s\n", strings.Join(d.ServersBefore, ", "), strings.Join(d.ServersAfter, ", "))
	}
	return errChanged
}

// load reads a spec from a file or an http(s) URL.
func load(ctx context.Context, spec string) (*model.Manifest, error) {
	data, _, err := core.FetchSpec(ctx, spec, core.NetworkOptions{})
	if err != nil {
		return nil, fmt.Errorf("fetching %s: %w", spec, err)
	}
	res, err := core.Load(ctx, data, core.LoadOptions{})
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", spec, err)
	}
	// A HAR capture has no tools until Load is told which endpoint to keep, so
	// two of them would always look the same.
	if res.Manifest.Format == "har" {
		return nil, fmt.Errorf("loading %s: a HAR capture is not an API description", spec)
	}
	return res.Manifest, nil
}
