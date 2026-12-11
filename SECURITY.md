# Security Policy

plugit-core handles API credentials and lets an AI agent call real APIs on a
user's behalf, so we take security reports seriously.

## Supported versions

Only the latest minor release receives security fixes.

## Reporting a vulnerability

**Please don't open a public issue.** Report it privately through
[GitHub Security Advisories](https://github.com/swayam5342/plugit-core/security/advisories/new).

Include what you can of:

- the affected version (the `github.com/swayam5342/plugit-core` line in your
  `go.mod`), Go version and OS,
- a description of the issue and its impact,
- steps, a minimal program, or a spec or fixture that reproduces it.

We aim to acknowledge reports within 7 days. We follow a **90-day coordinated
disclosure** window, from the report date until public disclosure. We'll agree on an
earlier date with you if a fix ships sooner.

## Scope

The scope is this library: the `core` and `model` packages and everything
under `internal/` that they use. In scope, among other things:

- leaks of credentials or secrets (tool results, errors, call records, traced
  requests, the parse child's environment),
- SSRF or private-network access while `NetworkOptions.AllowPrivate` is `false`,
- credentials sent to an origin other than the server's `Endpoint`,
- external `$ref` resolution, a parse-child escape, or resource exhaustion
  from a hostile spec,
- argument injection (path traversal, header CR/LF, unknown argument forwarding),
- bypasses of read-only mode or per-tool `deny`/`confirm` policy.

[ARCHITECTURE.md](ARCHITECTURE.md) §4 describes the threat model for
embedders: what the library enforces and what is left to you.

Out of scope: problems that need an attacker who already runs code as your
user; access control in front of `Server.Handler`, which has none by design
and is the embedder's job; the behavior of the upstream APIs you connect to;
and the plugit app, which has its own policy at
[github.com/swayam5342/plugit](https://github.com/swayam5342/plugit/security).
