---
created: '2026-12-02'
priority: low
status: pending
tags:
- forward-auth
- reverse-proxy
- middleware
- optional
title: Evaluate and optionally add a forward-auth adapter
---

Evaluate adding an optional forward-auth handler for reverse proxies while preserving the library's embedded-application focus.

Current state:
- The library primarily provides in-process web/API middleware for Go applications.
- Tinyauth supports forward-auth style integrations for proxies such as Traefik, nginx, Caddy, and Envoy. Use this as a design reference only; do not copy AGPL-licensed code.

Purpose:
- Allow a reverse proxy to ask the auth library whether a request is authenticated.
- Return identity headers that trusted proxies can forward to upstream applications.

Possible behavior:
- Expose `ForwardAuthHandler()` or equivalent.
- Return HTTP 200 with headers such as `Remote-User`, `Remote-Email`, and optionally `Remote-Groups` when authenticated.
- Return HTTP 401 for API/machine clients when unauthenticated.
- Redirect browser clients or expose a redirect location header depending on proxy conventions.
- Make emitted header names configurable.
- Document trusted-proxy requirements and header-spoofing risks.

Design considerations:
- This is conditional/optional and should not distort the core embedded-library API.
- Do not implement a standalone SSO server.
- Do not implement proxy-specific service discovery, Docker labels, Kubernetes ingress extraction, or ACLs.
- Clearly document that upstream applications must only trust these headers when they come through the configured proxy path.
- Evaluate whether this belongs in the core package, a subpackage, or examples before implementation.

Acceptance criteria:
- A clear go/no-go design decision is documented before code is added.
- If implemented, the handler supports at least one documented proxy configuration end to end.
- Identity headers are sanitized and configurable.
- Browser and non-browser unauthenticated behavior is explicit.
- Tests cover authenticated, unauthenticated, expired-session, and header-injection cases.
- Documentation includes a warning that proxy authentication does not replace application-level authorization.
