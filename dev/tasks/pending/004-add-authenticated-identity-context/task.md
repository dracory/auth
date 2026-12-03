---
created: '2026-12-02'
priority: high
status: pending
tags:
- architecture
- identity
- sessions
- api
title: Add a rich authenticated identity to request context
---

Add a backwards-compatible authenticated identity object to request context alongside the existing user ID.

Current state:
- Middleware exposes only `GetCurrentUserID(r)`.
- Sessions can store free-form values, but the middleware does not expose a normalized identity.
- Tinyauth normalizes local/OAuth/LDAP/Tailscale identities into a provider-aware user context. Use this as a design reference only; do not copy AGPL-licensed code.

Suggested shape:
```go
type AuthenticatedIdentity struct {
    UserID     string
    Provider   string
    Method     string
    Email      string
    Name       string
    Groups     []string
    AuthTime   time.Time
    SessionID  string
    Attributes map[string]string
}
```

Proposed behavior:
- Authentication middleware stores both the existing user ID value and the richer identity value in request context.
- `GetCurrentUserID(r)` remains unchanged for backwards compatibility.
- Add `GetCurrentIdentity(r) (AuthenticatedIdentity, bool)` or equivalent.
- Populate identity fields from the session and/or provider-specific post-auth metadata.
- Avoid requiring every session store implementation to support every field; missing optional fields are valid.
- Include impersonation metadata when impersonation is active, without hiding the effective user ID.

Design considerations:
- Keep the identity read-only from the application's perspective.
- Do not expose secrets, auth tokens, remember tokens, or raw session keys.
- Decide how much identity data belongs in the session versus how much must be resolved fresh from host callbacks.
- Consider versioned field names or stable constants for session metadata keys.

Acceptance criteria:
- Web and API middleware attach the same identity shape.
- Existing `GetCurrentUserID` behavior is unchanged.
- Identity includes method/provider when available.
- Session-backed and callback-backed authentication both have a documented population path.
- Unit tests cover complete, partial, missing, and expired session data.
- Documentation explains which fields are authoritative and which are advisory/cached.
