---
created: '2026-12-02'
priority: high
status: pending
tags:
- security
- rate-limiting
- authentication
title: Add account-level authentication throttling
---

Add throttling keyed by login identifier (email/username) in addition to the existing per-IP/per-endpoint throttling.

Current state:
- `utils.InMemoryRateLimiter` tracks `ip:endpoint`, which helps against broad abuse but not targeted brute-force attempts against one account from many IPs.
- Tinyauth uses account-keyed login attempts plus keyed locking so check/update sequences are atomic. Use this as a design reference only; do not copy AGPL-licensed code.

Proposed behavior:
- Normalize identifiers before keying (trim + lowercase email/username where appropriate).
- Track failed attempts per `identifier:endpoint` or equivalent composite key.
- Lock the identifier after a configurable number of failures for a configurable duration.
- Reset the failure counter after a successful login.
- Keep the existing IP/endpoint limiter enabled; account throttling is complementary, not a replacement.
- Return HTTP 429 with `Retry-After` when locked.
- Ensure concurrent requests cannot race the check/increment sequence.

Design considerations:
- Avoid user-enumeration differences in responses and timing.
- Do not store raw identifiers in logs if the project later adopts privacy-preserving logging; consider a keyed hash or opaque identifier internally.
- Keep the implementation storage-agnostic so Redis or another shared store can be adapted later.

Acceptance criteria:
- Password login and OTP verification enforce identifier-level throttling.
- Existing IP/endpoint throttling behavior remains unchanged.
- Successful authentication clears or resets the identifier failure state.
- Concurrent attempts cannot exceed the configured failure threshold.
- Table-driven tests cover lockout, reset-on-success, expiry, normalization, and concurrency.
- Documentation explains the interaction between IP throttling, account throttling, and email-send throttling.
