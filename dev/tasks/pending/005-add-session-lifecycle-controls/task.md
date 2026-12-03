---
created: '2026-12-02'
priority: high
status: pending
tags:
- sessions
- security
- architecture
title: Add session sliding expiration and maximum lifetime controls
---

Add explicit session lifecycle controls: sliding expiration, refresh thresholds, creation time, and absolute maximum lifetime.

Current state:
- Store-derived sessions default to `DefaultSessionTTL` (currently two hours).
- Remember-me has its own long-lived session and rotation logic.
- There is no general sliding-expiration or absolute-maximum-lifetime middleware/config.
- Tinyauth refreshes sessions near expiry while separately enforcing maximum lifetime. Use this as a design reference only; do not copy AGPL-licensed code.

Suggested configuration:
```go
type SessionLifecycleConfig struct {
    SessionTTL        time.Duration
    SlidingExpiration bool
    RefreshThreshold  time.Duration
    MaxLifetime       time.Duration
}
```

Proposed behavior:
- Record creation/authentication time separately from expiry.
- If sliding expiration is enabled, extend sessions only when they are within the refresh threshold; do not rewrite cookies on every request.
- Reject sessions older than `MaxLifetime` even if sliding renewal would otherwise keep them active.
- Delete or mark expired sessions when they are rejected.
- Integrate cleanly with remember-me rotation rather than creating a competing renewal path.
- Keep lifecycle behavior optional and backwards-compatible.

Design considerations:
- Reuse or generalize the optional `SessionUpdater` pattern currently used by remember-me where possible.
- Define behavior for stores that cannot update sessions in place.
- Avoid extending `ExpiresAt` in memory without persisting it.
- Document clock-skew and concurrent-request behavior.
- Consider whether refresh should rotate the session key, update expiry only, or leave rotation strictly to remember-me.

Acceptance criteria:
- Sessions near expiry can be renewed without changing public middleware behavior.
- Sessions younger than the refresh threshold do not cause unnecessary writes/cookie churn.
- Sessions past max lifetime are rejected even if their expiry timestamp is valid.
- Expired/rejected sessions are removed or invalidated where the store supports it.
- Tests cover boundary times, max lifetime, update-capable stores, update-incapable stores, and interaction with remember-me.
- Documentation clearly explains TTL, refresh threshold, max lifetime, and remember-me TTL.
