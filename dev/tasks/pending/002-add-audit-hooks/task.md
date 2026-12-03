---
created: '2026-12-02'
priority: high
status: pending
tags:
- security
- observability
- audit
title: Add dedicated authentication audit hooks
---

Add a dedicated audit-event hook interface for security-relevant authentication events.

Current state:
- `types.ObservabilityHooks` is metric-oriented and records counts/outcomes, but does not expose enough structured detail for audit logs.
- Tinyauth emits dedicated audit events for login success, login failure, and logout with provider, IP, and failure reason. Use this as a design reference only; do not copy AGPL-licensed code.

Proposed events:
- login success
- login failure, including a safe machine-readable reason
- logout
- registration success/failure
- password reset requested/completed
- impersonation start/stop

Suggested event fields:
- user ID when known
- email or normalized identifier when appropriate
- authentication method (`password`, `otp`, `magiclink`, `authknight`, future `oauth`)
- external provider when applicable
- IP address and user agent
- timestamp
- failure reason
- session ID or opaque session reference when safe
- impersonator/target IDs for impersonation events

Design considerations:
- Hooks must be optional and nil-safe.
- Hooks must be non-blocking or document that implementations must not block authentication flows.
- Never include passwords, OTPs, magic-link tokens, session keys, CSRF tokens, or other secrets in audit events.
- Preserve the existing `ObservabilityHooks` API; either add a separate `AuditHooks` interface or extend the model in a backwards-compatible way.
- Provide clear guidance for hosts that want structured JSON audit logs.

Acceptance criteria:
- Login success/failure and logout emit audit events in all built-in methods where practical.
- Failure events include stable reason codes without leaking account-enumeration details to clients.
- Hooks are invoked with request metadata (`IP`, `User-Agent`) already available through `types.UserAuthOptions` or equivalent.
- Unit tests verify event emission and absence of secret values.
- Documentation includes a `slog`-based example implementation.
