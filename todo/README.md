# To do

Follow-ups noted while building the docs site (core.plugit.swayam.li). None of these blocks a release.

## Library

- **Pass on the upstream's `Retry-After`.** When the upstream answers 429 or 503 with a `Retry-After` header, say so in the tool error ("upstream asked to retry in 20 s"), worded like the local rate-limit message. Add a test in `invoke`.
  - No circuit breaker and no automatic retries. A server usually has one model making one call at a time, and retrying a write can repeat it.
- **v0.1.1:** decide whether to tag the `ErrNoChildHook` doc fix (37f663a).
- **Before v1.0:** move the app's hint text out of library messages. HAR advice uses PlugIt's config syntax, and the Postman ignored-auth warning names `plugit add --header`.

## Docs site

- **After the merge:** check that the examples' GitHub links to their input files resolve.
- **Bump Astro to 7.5.x** once local Node is at least 22.23.4. Astro is pinned at 7.3.5 for now.
- **Gateway page:**
  - The tenant-name rule should say "starting with a letter or digit".
  - Move the token step out of the Windows sentence, so bash readers see it too.
- **Tool order:** the home page hero output and the demo list show the 8 tools in different orders. Pick one order for both.
- **Tool picker:** consider a radio group instead of `aria-pressed` buttons. Also render the buttons `disabled` until the script runs, so they aren't focusable but inert with JS off.
- **`examples/internal/exampletest`:** rename `drivRE` to `driveRE`. The directory mode is `0o750`; match the tutorial kit if that changes.
