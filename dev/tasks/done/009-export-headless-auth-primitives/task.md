---
created: '2026-12-05'
priority: high
status: done
tags:
- headless
- api
- authknight
- exports
title: Export headless auth primitives (PostAuth pipeline, provider verifier, JSON callback)
---

Implements proposal `dev/proposals/2026-12-05-headless-auth-mode.html`. SwiftAI
is the first confirmed headless consumer: it needs the package's post-auth
pipeline issuing Bearer tokens to a standalone static frontend, without
cookie/redirect flows. Today it must reimplement `internal/core.PostAuth`,
which has already drifted (missing `RegisterRules` and the
`RegistrationComplete` gate).

Work items:

1. **Export the post-auth pipeline.** Move `internal/core.PostAuth` (or an
   equivalent) to a public API returning `PostAuthResult{UserID, Token,
   Session, Redirect}` plus a headless-friendly "registration incomplete"
   signal (the current `Redirect=="/auth/register"` is web-shaped). Support
   options for cookie vs headless mode. Internal callers become thin wrappers;
   no behavior change for existing consumers.

2. **Export provider-token verification.** Extract the AuthKnight
   `once`→email exchange from `internal/api/api_authknight_callback` into an
   exported verifier (e.g. `authknight.VerifyOnce` or a `TokenVerifier`
   interface), so apps can compose their own JSON callback returning
   `{token, email, userID}`.

3. **Document the headless contract.** Docs section covering
   `UseCookies=false`, Bearer transport, `ApiAuthOrErrorMiddleware`,
   composing the exported pieces, and the token=session-key lifetime caveat.

4. **Export rate limiting:** export practical middleware/check helpers for apps
   mounting their own auth endpoints. This is required for the first version,
   not optional.

Acceptance criteria:

- An external module can run the full post-auth pipeline headlessly using
  only exported API — no `internal/` imports, no reimplementation.
- Existing browser cookie/redirect flows with `UseCookies=true` remain
  behavior-compatible (existing tests pass; any test updates are only for
  intentional documented bug fixes). `UseCookies=false` consistently suppresses
  auth/remember cookies across password, OTP/magiclink, and AuthKnight flows.
- A JSON AuthKnight callback can be composed from exported pieces.
- `go vet` / tests / examples updated; CHANGELOG entry added.
- Documented token-lifetime semantics for token-only consumers.
- Errors carry machine-inspectable pipeline stages while preserving existing
  public error strings for browser consumers.
- Rate-limit rejection responses set `Retry-After` and JSON content type
  before writing the 429 status.

Completion evidence (2026-12-06):

- Exported transport-neutral `auth.PostAuth` / `auth.PostAuthWithLogger` with
  `types.PostAuthResult.NeedsRegistration` and staged `types.PostAuthError`
  values; browser behavior is preserved through exported `auth.PostAuthWeb`.
- Exported `types.TokenVerifier` and concrete `authknight.Verifier`; the
  internal AuthKnight callback now uses the same implementation.
- Exported `middlewares.RateLimitMiddleware` and fixed rejection headers so
  429 responses carry JSON content and `Retry-After` correctly.
- Added `docs/headless.html`, README/CHANGELOG documentation, and a compileable
  `examples/headless` example.
- Verification in this checkout: `GOWORK=off go test ./...` passed;
  `GOWORK=off go build ./...` passed; `GOWORK=off go vet ./...` passed.
