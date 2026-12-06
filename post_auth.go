package auth

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/dracory/auth/internal/core"
	"github.com/dracory/auth/types"
)

// PostAuthWebDeps wires the exported browser/web post-auth pipeline.
type PostAuthWebDeps = types.PostAuthWebDeps

// PostAuthWebResult is the browser/web post-auth result, including Redirect.
type PostAuthWebResult = types.PostAuthWebResult

// PostAuth runs the transport-neutral headless post-authentication pipeline:
// allowlist → find-or-create user → registration rules → active check →
// session create → registration-completion check. It never writes cookies,
// never computes redirects, and never issues remember-me sessions.
//
// The returned error is normally a *types.PostAuthError: Error() remains the
// safe public message while types.PostAuthErrorStage exposes the failed stage
// for API-specific mapping and observability.
func PostAuth(ctx context.Context, email string, options types.UserAuthOptions, hooks types.PostAuthHooks) (*types.PostAuthResult, error) {
	return core.PostAuthHeadless(ctx, email, options, hooks, nil)
}

// PostAuthWithLogger is PostAuth with optional internal diagnostic logging.
// The logger is used only for server-side diagnostics and never changes the
// safe public error message.
func PostAuthWithLogger(ctx context.Context, email string, options types.UserAuthOptions, hooks types.PostAuthHooks, logger *slog.Logger) (*types.PostAuthResult, error) {
	return core.PostAuthHeadless(ctx, email, options, hooks, logger)
}

// PostAuthWeb runs the browser/web post-auth pipeline used by the package's
// own browser flows. It delegates user/session policy to the same headless
// pipeline and then applies cookies, remember-me, registration redirects, and
// safe backURL handling.
func PostAuthWeb(ctx context.Context, w http.ResponseWriter, r *http.Request, email string, backURL string, deps PostAuthWebDeps) (*PostAuthWebResult, error) {
	return core.PostAuth(ctx, w, r, email, backURL, deps)
}
