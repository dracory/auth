---
created: '2026-12-02'
priority: medium
status: pending
tags:
- totp
- mfa
- security
- feature
title: Add TOTP as a composable second factor
---

Add TOTP-based multi-factor authentication as a second authentication step, not as a standalone login method.

Current state:
- The method system can support additional methods, but TOTP should compose with password, OTP, magic-link, or OAuth rather than replace them.
- Tinyauth uses a restricted pending-TOTP session after password verification, then replaces it with a fully authenticated session after TOTP verification. Use this as a design reference only; do not copy AGPL-licensed code.

Scope:
- Introduce a second-factor abstraction that can be required after primary authentication.
- Support TOTP enrollment, verification, and disable/reset flows through host callbacks.
- Represent pending second-factor state without treating the user as fully authenticated.
- Replace or upgrade the pending session only after successful verification.
- Rate-limit TOTP attempts using both existing endpoint throttling and the account-level throttling from task `001-add-account-level-throttling`.
- Consider recovery codes, but treat them as a separate follow-up if the scope becomes too large.

Possible abstraction:
```go
type SecondFactor interface {
    Required(ctx context.Context, userID string) (bool, error)
    Begin(ctx context.Context, userID string, options types.UserAuthOptions) error
    Verify(ctx context.Context, userID string, input any, options types.UserAuthOptions) error
}
```

Design considerations:
- Pending sessions must not satisfy normal authenticated middleware.
- Successful verification must rotate/replace the session credential.
- Failed TOTP attempts must not leak whether the account exists.
- TOTP secrets must never appear in audit logs, metrics, errors, or responses.
- Enrollment must require an authenticated session and preferably recent authentication.
- Evaluate whether to use a small maintained TOTP dependency or implement RFC 6238 with the standard library; do not add dependencies casually.

Acceptance criteria:
- Users with TOTP enabled cannot complete login with only the first factor.
- Pending-TOTP sessions are rejected by normal authenticated middleware.
- Correct TOTP completes authentication and issues a fresh authenticated session.
- Incorrect TOTP is throttled and audited.
- Enrollment, verification, and disable flows have tests.
- Documentation includes host callback requirements and secret-storage guidance.
