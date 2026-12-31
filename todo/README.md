# To do

- **`Server.Close` waits for running HTTP calls.** Its doc says in-flight calls are cancelled, but over `Handler` it blocks until each upstream call ends or times out (30 s by default). Tie the tool call's context to the server's. Found while building plugit-gateway, which closes servers in the background because of it.
- **PlugIt, when it moves to the next release of this module:** library messages no longer name PlugIt's commands, flags or config keys, so the app adds its own.
  - `TestSyncNotValidJSONHintNamesSourceFormat` fails until `ErrUnsupportedFormat` gets the `source.format` hint in the app.
  - Also worth a hint there: `ErrNoRefreshToken` (`plugit auth`), `ErrHAREndpointMismatch` and `ErrHARRetemplateNeedsCapture` (`plugit sync`), a tool set to deny (`plugit edit`), `network.allow_private`, and the HAR header advice (`fixed:`).
  - The first `plugit sync` after the upgrade lists each GraphQL tool with a truncated selection as changed ("ingest issues"), because that message was reworded.
