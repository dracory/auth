---
created: '2026-12-02'
priority: high
status: pending
tags:
- oauth
- oidc
- authentication
- feature
title: Add a generic OAuth/OIDC login method
---

Add a built-in OAuth/OIDC consumer login method implementing `types.Method`.

Current state:
- `types.Method` explicitly anticipates custom methods such as OAuth.
- `NewMultiMethodAuth` already supports composable login methods.
- `types.PostAuthHooks` already centralizes email gating, user lookup/creation, active checks, session creation, cookies, and redirects.
- Tinyauth provides a useful design reference: PKCE, server-side pending OAuth sessions, state validation, provider mismatch checks, safe redirect validation, provider presets, configurable claim mapping, and optional verified-email enforcement. Use it as a design reference only; do not copy AGPL-licensed code.

Scope:
- Implement an OAuth2/OIDC relying-party/client method.
- Support generic providers through explicit auth/token/userinfo or issuer discovery configuration.
- Include presets for Google and GitHub if they can be maintained with small, well-tested adapters.
- Use PKCE for authorization-code flow.
- Store state, nonce, PKCE verifier, return path, and expiry in a server-side pending transaction.
- Validate callback state, nonce where applicable, provider identity, and expiry.
- Validate post-login return paths using existing safe-return-path semantics.
- Extract normalized claims (`sub`, `email`, `email_verified`, `name`, `preferred_username`, groups if available).
- Allow configurable claim mapping for non-standard providers.
- Optionally reject unverified provider emails.
- Integrate with `types.PostAuthHooks` rather than duplicating user/session/redirect logic.

Non-goals:
- Do not implement an OIDC provider/server.
- Do not implement LDAP or enterprise directory synchronization.
- Do not store provider access tokens unless explicitly required and documented; login-only flows should discard them.

Suggested API shape:
```go
type OAuthProviderConfig struct {
    Name         string
    ClientID     string
    ClientSecret string
    IssuerURL    string
    AuthURL      string
    TokenURL     string
    UserinfoURL  string
    Scopes       []string
    ClaimMapping OAuthClaimMapping
}

func NewOAuthMethod(cfg OAuthProviderConfig, hooks types.PostAuthHooks) types.Method
```

Acceptance criteria:
- The method can be mounted through `NewMultiMethodAuth`.
- Callbacks reject missing, expired, reused, or mismatched state.
- Callbacks reject provider/endpoint mismatches.
- PKCE verification is used for the token exchange.
- Unsafe return paths are ignored or rejected.
- User creation/lookup uses the existing post-auth pipeline.
- Tests use a fake OAuth provider/server and cover success, cancellation, state mismatch, token-exchange failure, missing email, unverified email, and claim mapping.
- Documentation includes Google and generic OIDC examples.
