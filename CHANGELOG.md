# Changelog

## Unreleased

### Added
- `authknight.WithEndpoint` allows verification endpoint overrides for legacy or compatible AuthKnight services; `authknight.EmbedWhoEndpoint` identifies the embedded-flow compatibility path and `authknight.LegacyWhoEndpoint` identifies the deprecated `/api/who` path.
- Exported headless post-auth primitives: `auth.PostAuth` runs the
  transport-neutral pipeline (allowlist, find-or-create, registration rules,
  active check, session creation, registration-completion state) without
  cookies, redirects, or remember-me side effects; `auth.PostAuthWeb` exposes
  the browser/web wrapper built on the same policy pipeline.
- `types.PostAuthResult.NeedsRegistration`, stable `types.PostAuthStage`
  values, and `types.PostAuthError`/`types.PostAuthErrorStage` let API
  consumers map failures without parsing or exposing internal error details.
- `types.TokenVerifier`/`types.VerifiedIdentity` and the exported
  `authknight` verifier package implement the AuthKnight `once`→email wire
  protocol for application-owned JSON login endpoints.
- `middlewares.RateLimitMiddleware` and
  `middlewares.RateLimitMiddlewareWithOptions` export endpoint/IP throttling
  for application-owned auth endpoints, including observability and trusted
  proxy IP-resolution hooks.
- Remember-me wired end-to-end: `SetRememberMeEnabled`/`SetRememberMeDays`/
  `GetSecureCookies` on the implementation populate `core.PostAuthDeps`
  (previously never set, so `PostAuthHooks.IssueRememberSession` could not
  fire). Opt-in checkbox on the built-in login pages posts `remember=true`;
  the OTP flow carries the choice through sessionStorage to code-verify.
- `middlewares.RememberMeMiddleware` promoted to the public `middlewares`
  package and upgraded: grace-window rotation (consumed remember sessions
  are shortened to `RotationGrace`, never extended), optional `UserIsActive`
  revocation, `Enabled` master switch (misuse checks still run when off),
  same-request Cookie-header rewrite so downstream auth middleware sees the
  minted session immediately. `SessionUpdater` optional interface lets
  stores shorten sessions in place; `utils.MemSessionStore` implements it.
- Page JavaScript extracted from Go string literals into `//go:embed`-ed
  `.js` files under `internal/ui/**` (see
  `dev/proposals/2026-10-30-extract-page-scripts-to-js-files.md`), with a
  `js-syntax-check` CI job running `node --check` over all of them.
- `MultiMethodAuth` now mounts `GET /logout` and `POST /api/logout`
  (previously absent — the routes 404'd under a multi-method mux).
- Per-page copy customization: `types.PageOptions` (one `*PageOptions`
  struct per built-in page — title, subtitle, field labels/placeholders,
  button and footer text) on `ConfigShared.PageOptions`, plus
  `SetPageOptions`/`Set<Page>PageOptions` setters. Empty fields render
  the built-in copy, so the zero value is today's pages.
- Global legal links: `ConfigShared.LegalLinks` (`Terms`/`Privacy`
  `LegalLink{Label, URL, Target}`) renders "By continuing, you agree to
  …" inside the card on login/register-type pages. `LinkTargetModal`
  opens the page in an iframe overlay (requires the target to permit
  framing — `X-Frame-Options`/CSP `frame-ancestors` apply).

### Fixed
- `middlewares.ApiAuthOrErrorMiddleware` rejection responses are now sent
  with HTTP 401 instead of an implicit HTTP 200. The JSON error envelope is
  unchanged; clients, caches, and security monitoring key off status codes,
  so unauthenticated API requests must not look like successes.
- Rate-limit rejection responses now set `Retry-After` and the JSON content
  type before writing HTTP 429. Previously those headers were written after
  the status and were silently dropped.
- `UseCookies=false` is now honored consistently by post-auth pipeline
  password, OTP/magiclink, and AuthKnight flows: neither the auth-cookie hook
  nor remember-me session issuance runs for token-only hosts.
- `altAuthImpl` (the multi-method alternatives decorator) hid the wrapped
  impl's capability interfaces, so `AuthPasswordInterface` assertions in
  `ApiLoginWithAuth`/`ApiPasswordRestoreWithAuth`/`ApiRegisterWithAuth`
  failed with 500. Added `types.UnwrapAuth` and `altAuthImpl.Unwrap`; the
  handlers unwrap before asserting.
- `authStore` in the shared page helpers threw on `undefined` values
  (`response.data.user` is never returned by the login API), so a
  successful login surfaced the generic error toast. It now skips
  undefined values.
- Login code verification: the segmented input was hardcoded to 6
  digit-only boxes while issued codes are 8 uppercase consonants, so a
  real code could never be entered. Now 8 alphanumeric boxes
  (auto-uppercased), matching `utils.LoginCodeLength`.

### Changed
- AuthKnight verification now uses the canonical flow-neutral form POST `/api/v1/who` endpoint instead of deprecated form POST `/api/who`, keeping the once credential out of URL query logs; transport errors still redact the credential defensively.
- **Breaking:** registration and password-restore callbacks now receive
  *raw* `first_name`/`last_name` — the APIs no longer apply
  `html.EscapeString` at collection time. Escaping is a presentation
  concern and corrupted stored data for non-HTML consumers (JSON, CSV,
  plain-text email). The package's own pages already escape at render
  via `hb`. **Migration:** if your templates or email bodies render
  these values without escaping, add escaping — or validate/reject
  markup characters in `FuncUserRegister`.

## v0.40.0 — 2026-10-30

### Breaking
- `types.SessionStoreInterface` now requires `NewSession() SessionInterface`
  (store mints its concrete session type). Host adapters (e.g. a
  sessionstore adapter) must add the method before upgrading.
- Code verification requires `nonce` (and `email` for login verify) —
  pre-upgrade in-flight codes will not verify.
- `ConfigShared.FuncLayout` is now a full-document callback
  `func(w, r, title, body, options LayoutOptions) string` matching the
  blogadmin/shopadmin contract, replacing `func(content string) string`
  which only wrapped the inner card. Returning `""` falls back to the
  package's standalone document. `GetLayout`/`SetLayout` and
  `PageOptions.Layout` changed accordingly, and `PageRender` now takes the
  `*http.Request`.
- Built-in pages are restyled (v3): page title + muted subtitle above a
  centered `shadow-sm` card, unified footer links — `card-header`
  blocks, `btn-info`/`btn-warning` footer buttons, and `btn-success`
  primaries are gone.
- jQuery, vendored Bootstrap JS/CSS, and web.js are no longer loaded —
  `uncdn` dependency removed from `go.mod`. Page scripts are vanilla JS
  (`fetch`/`URLSearchParams`); assets come from CDN links.

### Added
- `BrandName`/`BrandTagline`/`BrandLogoURL`/`LoginAlternatives` config on
  built-in pages, with an "or" divider + outlined sibling-method buttons.
- `PageLoginWithAPI` — method pages post to their own mount path so
  secondary methods (`/login-otp`, `/login-magiclink`) work under
  `NewMultiMethodAuth`; registration routes are also mounted from the
  password impl via `registrationImpl()`.
- Password restore/reset ajax mounted at `/api/restore-password` and
  `/api/reset-password` (matching the page scripts).
- Segmented 6-digit OTP input: auto-advance, backspace nav, paste
  distribution, auto-submit, `one-time-code` autocomplete.
- `authStore`/`authTo` — byte-compatible replica of web.js credential
  storage (obfuscation key + `&&expires`), so hosts running web.js still
  read the auth credentials.
- `ensureAssetsJS` — client-side loader that injects CDN assets
  (Bootstrap CSS, bootstrap-icons, Notiflix) only when the document
  doesn't already have them; host-provided versions always win. Opt out
  entirely via `window.AUTH_ASSETS_PROVIDED`/`data-auth-assets`.
- Notiflix toasts for form feedback (`Notify.failure`/`success`), with
  graceful fallback to inline alert divs when the library is absent.

### Added (earlier in this cycle)
- Nonce-bound verification codes (logincode:/registercode:), attempt
  limiting, per-email send throttling, constant-time compare.
- Password anti-enumeration via optional `FuncUserExists` + dummy bcrypt.
- `SessionInterface`/`SessionStoreInterface` + `MemSessionStore` +
  `FuncSessionCreate` (store-derived by default).
- Magic-link send/callback (`BindIP` opt-in, single-use, safe-return).
- `FuncEmailEnqueue` queue-safe delivery + `ResolveDeliveryKey`/
  `ConsumeDeliveryKey` worker helpers.
- `types.Method` + `NewMultiMethodAuth` multi-method mux.
- `LoginAlternatives` fragment + per-route `SetRateLimits`.
- `PostAuthHooks` pipeline + `IsSafeBackURL`.
- Remember-me: `IssueRememberSession`/`IssueAuthSession`,
  `RememberMeMiddleware`, logout cleanup.
