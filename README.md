# plugit-core

plugit-core is a Go library that turns an API description into a curated,
safe [MCP](https://modelcontextprotocol.io) server. It ingests OpenAPI 3.x,
Swagger 2.0, Postman collections, GraphQL (an SDL schema or an introspection
result) and HAR captures. You pick the tools to expose, and it serves them
over stdio or Streamable HTTP. Every call goes through one hardened pipeline:
policy, argument validation, origin-bound credentials, an SSRF-guarded HTTP
client and redaction. It is the library behind the
[plugit](https://github.com/swayam5342/plugit) command, and any Go program
can embed it.

Docs: https://core.plugit.swayam.li

## Install

```sh
go get github.com/swayam5342/plugit-core@latest
```

The import path is `github.com/swayam5342/plugit-core` and the package name
is `core`. The data types are in `github.com/swayam5342/plugit-core/model`.

## Required: the parse-child hook

`core.Load` parses untrusted specs in a **child process**: it re-executes
your program with a hidden argument. A parser panic (libopenapi can panic on
goroutines it starts itself, where nothing can recover it), a hang or runaway
output then fails one `Load` instead of taking your program down. For that to
work, `main` must run the hook before anything else: before flag parsing,
logging setup, or anything that reads stdin or writes stdout. Without it,
`Load` fails with `core.ErrNoChildHook` and never parses. A test package that
calls `Load` needs the same hook in `TestMain`.

```go
package main

import (
	"context"
	"fmt"
	"os"

	core "github.com/swayam5342/plugit-core"
)

func main() {
	if core.IsParseChild() {
		os.Exit(core.RunParseChild())
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: petstore SPEC ENDPOINT")
		os.Exit(2)
	}
	if err := run(context.Background(), os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "petstore:", err) // stdout carries JSON-RPC
		os.Exit(1)
	}
}
```

## Quickstart

Load a spec, select its read-only tools, and serve them to one MCP client
over stdio. Together with the block above, this is a complete `main.go`:

```go
func run(ctx context.Context, spec, endpoint string) error {
	data, _, err := core.FetchSpec(ctx, spec, core.NetworkOptions{}) // a file or an http(s) URL
	if err != nil {
		return err
	}
	res, err := core.Load(ctx, data, core.LoadOptions{}) // parsed in the child
	if err != nil {
		return err
	}
	sel, err := core.Select(res.Manifest, core.Selection{Safety: []string{"read-only"}}, "")
	if err != nil {
		return err
	}
	for _, t := range sel.Tools() {
		badge, target := core.Describe(t)
		fmt.Fprintf(os.Stderr, "serving %s: %s %s\n", t.Name, badge, target)
	}
	srv, err := core.NewServer(ctx, core.ServerConfig{
		Name: "petstore", Version: "0.1.0",
		Manifest: res.Manifest, Selected: sel,
		Endpoint: endpoint, // credentials go only to this origin
	})
	if err != nil {
		return err
	}
	defer srv.Close()
	return srv.ServeStdio(ctx, os.Stdin, os.Stdout)
}
```

```sh
go build -o petstore .
./petstore petstore3.json https://petstore3.swagger.io/api/v3
```

Point an MCP client's stdio server entry at that command. The server is
read-only by default: write tools aren't listed or called unless
`ServerConfig.Mode` is `core.ModeConfirmWrites` or `core.ModeFull`.
`Server.Handler` serves Streamable HTTP instead, and `Server.ServeLoopback`
does it on a loopback address with a bearer token. `examples/gateway` is a
larger example: a multi-tenant HTTP gateway.

## Credentials

A server gets its credential from a `core.CredentialSource`, which
`NewServer` calls once. The library never reads a secret from the
environment, a file or a keyring itself: your source decides. Here is one
that reads a bearer token from an environment variable:

```go
// envToken is a CredentialSource: a bearer token from an environment variable.
type envToken string

func (e envToken) Credential(context.Context) (core.Credential, error) {
	tok := os.Getenv(string(e))
	if tok == "" {
		return core.Credential{}, fmt.Errorf("%s is not set", string(e))
	}
	return core.Credential{Type: "bearer", Secret: tok}, nil
}
```

Pass it as `ServerConfig.Credentials: envToken("PETSTORE_TOKEN")`.
`Credential.Type` is `bearer`, `header`, `query` or `basic`. Put every other
secret value of the credential in `Credential.ExtraSecrets` so it is redacted
too. Keep secrets out of command-line arguments and config files.

For OAuth 2.0, `core.OAuthCredentials` is a ready-made source. It caches the
access token, refreshes it before it expires and drops it on a 401:

```go
creds := core.OAuthCredentials(core.OAuthConfig{
	Flow:         "client_credentials",
	TokenURL:     "https://auth.example.com/oauth/token",
	ClientID:     "my-client",
	ClientSecret: os.Getenv("EXAMPLE_CLIENT_SECRET"),
	Scopes:       []string{"read"},
})
```

The `device_code` flow also needs `OAuthConfig.DeviceURL` and
`OAuthConfig.Store`, a `RefreshStore` that keeps the refresh token. Its
`Refresh` must be atomic across processes
(ARCHITECTURE.md §2 has the contract). `core.StartDeviceSignIn` runs the
sign-in.

## Security model

The zero value of every options struct is the safe setting, and every
relaxation is an explicit field. Specs are parsed in the child process, and
external `$ref`s are never resolved. A server is read-only, and fixed params
never reach the model. The HTTP client checks the resolved IP when it
connects and refuses private addresses (cloud-metadata addresses always).
Redirects go only to the same origin. A credential is attached only to
requests for the `Endpoint` origin. Every secret is masked in its raw,
percent-encoded, base64 and JSON-escaped forms in results, errors and call
records.

What stays yours: authentication and TLS in front of `Server.Handler` (it
has **no access control**), where secrets live, and the mode and network
relaxations you choose. [ARCHITECTURE.md](ARCHITECTURE.md) §4 has the full
model. Report vulnerabilities as [SECURITY.md](SECURITY.md) says.

## Names you'll see

The library comes from the plugit app, and a few of its names still say so.
They are the library's own names, not a sign that you need the app:

| Name | What it is |
|---|---|
| `plugit_confirm` | The elicitation the server sends when a tool's policy asks the user to confirm a call |
| `PLUGIT_PARSE_CHILD` | The environment variable that marks the parse child. Don't set it in your own environment: a process that has it takes itself for a child, and `Load` fails closed with `ErrNoChildHook` |
| `plugit_har_shapes` | The root key of the value-free shapes document a HAR capture is scrubbed to (`LoadResult.Snapshot`) |
| `plugit …` hints | Some error and lint texts suggest an app command, such as "run `plugit auth`" or "re-run plugit sync". In your program, do the equivalent: sign in again, or reload from the original input |

The hints will move into the app before v1.0.

## Stability

plugit-core is `v0.x`. Breaking changes are allowed in any release until
v1.0, and the release notes list them. Pin the version you build against.

## History

This repository starts at the split of the library out of plugit. The older
history, from the first commit to the split, is in
[github.com/swayam5342/plugit](https://github.com/swayam5342/plugit).

## License

[Apache-2.0](LICENSE).
