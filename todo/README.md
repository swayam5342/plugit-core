# To do

Follow-ups noted while building the docs site (core.plugit.swayam.li). None of these blocks a release.

## Library

- **Pass on the upstream's `Retry-After`.** When the upstream answers 429 or 503 with a `Retry-After` header, say so in the tool error ("upstream asked to retry in 20 s"), worded like the local rate-limit message. Add a test in `invoke`.
  - No circuit breaker and no automatic retries. A server usually has one model making one call at a time, and retrying a write can repeat it.
- **v0.1.1:** decide whether to tag the `ErrNoChildHook` doc fix (37f663a).
- **Before v1.0:** move the app's hint text out of library messages. HAR advice uses PlugIt's config syntax, and the Postman ignored-auth warning names `plugit add --header`.
