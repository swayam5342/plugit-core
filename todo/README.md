# To do

- **PlugIt, when it moves to the next release of this module:** library messages no longer name PlugIt's commands, flags or config keys, so the app adds its own.
  - `TestSyncNotValidJSONHintNamesSourceFormat` fails until `ErrUnsupportedFormat` gets the `source.format` hint in the app.
  - Also worth a hint there: `ErrNoRefreshToken` (`plugit auth`), `ErrHAREndpointMismatch` and `ErrHARRetemplateNeedsCapture` (`plugit sync`), a tool set to deny (`plugit edit`), `network.allow_private`, and the HAR header advice (`fixed:`).
  - The first `plugit sync` after the upgrade lists each GraphQL tool with a truncated selection as changed ("ingest issues"), because that message was reworded.
