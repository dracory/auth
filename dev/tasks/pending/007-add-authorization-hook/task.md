---
created: '2026-12-02'
priority: medium
status: pending
tags:
- authorization
- middleware
- architecture
title: Add lightweight authorization hooks to middleware
---

Add optional authorization hooks to the existing authentication middleware without implementing a full ACL/policy engine.

Current state:
- Middleware authenticates and appends the user ID to request context.
- Authorization is entirely host-owned.
- Tinyauth has a policy engine with allow/deny/abstain rules, but a full ACL system is likely out of scope for this library. Use the underlying separation-of-concerns idea only; do not copy AGPL-licensed code.

Proposed behavior:
- Add an optional authorization callback to web and API middleware.
- Run it only after authentication succeeds.
- Pass the authenticated identity once task `004-add-authenticated-identity-context` is available.
- Deny with redirect or configurable web behavior in web middleware.
- Deny with a JSON forbidden response in API middleware.

Possible shape:
```go
type AuthorizeFunc func(ctx context.Context, identity types.AuthenticatedIdentity, r *http.Request) (bool, error)
```

Design considerations:
- Authentication and authorization remain separate.
- Nil authorization hook preserves current behavior.
- Do not encode app-specific roles, permissions, tenancy, or ACL policy language into the library.
- Document examples for roles, groups, ownership checks, and simple route guards.
- Decide whether authorization errors should fail closed with 500/403 and how much detail may be exposed.

Acceptance criteria:
- `WebAuthOrRedirectMiddleware` and `ApiAuthOrErrorMiddleware` support optional authorization callbacks.
- Existing behavior is unchanged when the hook is nil.
- Hook denial produces a 403-style response or configured web redirect.
- Hook errors fail closed.
- Tests cover allow, deny, error, unauthenticated, and nil-hook behavior.
- Documentation emphasizes that the hook is authorization extension, not a built-in ACL engine.
