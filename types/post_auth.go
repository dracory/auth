package types

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
)

// PostAuthHooks is the optional rule/pipeline hook set every login method's
// verify path funnels through: allowlist → find-or-create user → active
// check → session create → auth cookie → safe redirect. All fields are
// optional; nil hooks apply sane defaults (allow all emails, no active
// check, no custom redirect, no extra rules).
type PostAuthHooks struct {
	// EmailAllowed gates the email; deny message returned when false.
	EmailAllowed func(ctx context.Context, email string) (allowed bool, denyMessage string)

	// UserFindByEmailOrCreate resolves email→userID, creating the user if
	// needed. Vault/blind-index apps implement their lookup here.
	UserFindByEmailOrCreate func(ctx context.Context, email string, options UserAuthOptions) (userID string, err error)

	// UserIsActive rejects inactive/banned accounts.
	UserIsActive func(ctx context.Context, userID string, options UserAuthOptions) bool

	// SessionCreate issues the post-auth session; supersedes
	// FuncSessionCreate for pipeline consumers.
	SessionCreate func(ctx context.Context, userID string, options UserAuthOptions) (SessionInterface, error)

	// SetAuthCookie writes the auth cookie; falls back to the module's
	// default cookie writer when nil.
	SetAuthCookie func(w http.ResponseWriter, r *http.Request, token string)

	// RedirectURL computes the post-login destination (role-aware).
	RedirectURL func(ctx context.Context, userID string) string

	// RegistrationComplete reports whether the user's registration is
	// finished. When set and it returns false, the pipeline redirects to
	// {endpoint}/register — the package's completion form — instead of
	// consulting RedirectURL. This is the package-owned counterpart of
	// "OTP-created users must complete their profile".
	RegistrationComplete func(ctx context.Context, userID string) (completed bool, err error)

	// RegisterRules returns arbitrary rules that must all pass for the
	// flow to continue (covers project-specific rules without a closed
	// enum). First failure short-circuits.
	RegisterRules func(ctx context.Context, email string) []PostAuthRule

	// IssueRememberSession creates a marked long-lived session
	// (utils.RememberSessionMarker) for remember-me. Called only when
	// remember-me is enabled AND the user opted in; the pipeline sets the
	// remember cookie with the returned session key.
	IssueRememberSession func(ctx context.Context, userID string, options UserAuthOptions) (SessionInterface, error)
}

// PostAuthRule is the minimal rule contract for pipeline rules — kept
// independent so dracory/rule implementations adapt trivially.
type PostAuthRule interface {
	Passes() bool
	// FailMessage returns the message shown when the rule fails.
	FailMessage() string
}

// PostAuthResult is the transport-neutral result of the headless post-auth
// pipeline. Token is the created session key when SessionCreate is configured.
// NeedsRegistration is machine-readable state for API clients; browser flows
// translate it into the package registration redirect.
type PostAuthResult struct {
	UserID            string
	Token             string
	Session           SessionInterface
	NeedsRegistration bool
}

// PostAuthWebDeps wires the browser/web post-auth pipeline. AuthCookieSet is
// the module's cookie writer when hooks.SetAuthCookie is nil.
type PostAuthWebDeps struct {
	Hooks         PostAuthHooks
	Options       UserAuthOptions
	Logger        *slog.Logger
	AuthCookieSet func(w http.ResponseWriter, r *http.Request, token string)

	// Remember-me: when enabled and the request opted in, the pipeline
	// issues a marked long-lived session via hooks.IssueRememberSession and
	// sets the remember cookie.
	RememberMeEnabled  bool
	RememberMeDays     int
	RememberCookieName string
	SecureCookies      bool

	// Endpoint is the auth mount point (e.g. "/auth") — used to build the
	// registration-completion redirect when the headless pipeline reports
	// NeedsRegistration.
	Endpoint string
}

// PostAuthWebResult is what the browser/web caller hands back to the client.
type PostAuthWebResult struct {
	UserID   string
	Token    string // session key or auth token — for API/cookie use
	Redirect string
	Session  SessionInterface

	// NeedsRegistration is true when the RegistrationComplete hook rejected
	// the profile. Browser consumers normally use Redirect instead; headless
	// consumers use this machine-readable field directly.
	NeedsRegistration bool
}

// PostAuthStage identifies the pipeline stage that produced an error. The
// values are stable machine-readable API contract for headless consumers.
type PostAuthStage string

const (
	PostAuthStageEmailAllowed      PostAuthStage = "email_allowed"
	PostAuthStageUserFindOrCreate  PostAuthStage = "user_find_or_create"
	PostAuthStageRegisterRules     PostAuthStage = "register_rules"
	PostAuthStageUserActive        PostAuthStage = "user_active"
	PostAuthStageSessionCreate     PostAuthStage = "session_create"
	PostAuthStageRegistrationCheck PostAuthStage = "registration_check"
)

// PostAuthError preserves the exact public user-facing message while exposing
// the failed pipeline stage to machine consumers. Err optionally carries the
// underlying internal error for errors.As/errors.Is inspection; it is never
// reflected in Error(), so browser responses do not leak internals.
type PostAuthError struct {
	Stage   PostAuthStage
	Message string
	Err     error
}

// Error returns the safe public message.
func (e *PostAuthError) Error() string { return e.Message }

// Unwrap returns the underlying internal error, if any.
func (e *PostAuthError) Unwrap() error { return e.Err }

// PostAuthErrorStage extracts the pipeline stage from err. It returns false
// when err is not a PostAuthError.
func PostAuthErrorStage(err error) (PostAuthStage, bool) {
	var postAuthErr *PostAuthError
	if err != nil && errors.As(err, &postAuthErr) {
		return postAuthErr.Stage, true
	}
	return "", false
}
