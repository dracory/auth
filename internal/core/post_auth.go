package core

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
	"github.com/dracory/req"
)

// PostAuthDeps is kept as the internal name for the exported web pipeline
// dependency type.
type PostAuthDeps = types.PostAuthWebDeps

// PostAuthResult is kept as the internal name for the exported web pipeline
// result type.
type PostAuthResult = types.PostAuthWebResult

func postAuthError(stage types.PostAuthStage, message string, err error) error {
	return &types.PostAuthError{Stage: stage, Message: message, Err: err}
}

// PostAuthHeadless runs the transport-neutral post-authentication policy
// pipeline: allowlist → find-or-create user → registration rules → active
// check → session create → registration-completion check. It never writes
// cookies, never computes redirects, and never issues remember-me sessions.
func PostAuthHeadless(ctx context.Context, email string, options types.UserAuthOptions, hooks types.PostAuthHooks, logger *slog.Logger) (*types.PostAuthResult, error) {
	// 1. Allowlist — must run here (middleware may not cover auth routes).
	if hooks.EmailAllowed != nil {
		if allowed, denyMsg := hooks.EmailAllowed(ctx, email); !allowed {
			if denyMsg == "" {
				denyMsg = types.MsgInvalidCredentials
			}
			return nil, postAuthError(types.PostAuthStageEmailAllowed, denyMsg, nil)
		}
	}

	// 2. Find-or-create user.
	var userID string
	if hooks.UserFindByEmailOrCreate != nil {
		uid, err := hooks.UserFindByEmailOrCreate(ctx, email, options)
		if err != nil {
			if logger != nil {
				logger.Error("post-auth: user find-or-create failed",
					slog.String("error", err.Error()),
					slog.String("email", email))
			}
			return nil, postAuthError(types.PostAuthStageUserFindOrCreate, types.MsgFailedToProcess, err)
		}
		userID = uid
	}

	// 3. Arbitrary registration rules — first failure short-circuits.
	if hooks.RegisterRules != nil {
		for _, rule := range hooks.RegisterRules(ctx, email) {
			if rule != nil && !rule.Passes() {
				return nil, postAuthError(types.PostAuthStageRegisterRules, rule.FailMessage(), nil)
			}
		}
	}

	// 4. Active check.
	if hooks.UserIsActive != nil && userID != "" {
		if !hooks.UserIsActive(ctx, userID, options) {
			return nil, postAuthError(types.PostAuthStageUserActive, types.MsgUserInactive, nil)
		}
	}

	// 5. Session create → credential.
	var token string
	var session types.SessionInterface
	if hooks.SessionCreate != nil && userID != "" {
		s, err := hooks.SessionCreate(ctx, userID, options)
		if err != nil || s == nil || s.GetKey() == "" {
			return nil, postAuthError(types.PostAuthStageSessionCreate, types.MsgFailedToProcess, err)
		}
		session = s
		token = s.GetKey()
	}

	// 6. Registration-completion state. This is policy, not a transport
	// redirect, so headless clients can enforce the same gate as browsers.
	needsRegistration := false
	if hooks.RegistrationComplete != nil && userID != "" {
		completed, err := hooks.RegistrationComplete(ctx, userID)
		if err != nil {
			return nil, postAuthError(types.PostAuthStageRegistrationCheck, types.MsgFailedToProcess, err)
		}
		needsRegistration = !completed
	}

	return &types.PostAuthResult{
		UserID:            userID,
		Token:             token,
		Session:           session,
		NeedsRegistration: needsRegistration,
	}, nil
}

// PostAuth runs the browser/web post-authentication pipeline. It delegates
// all user/session policy to PostAuthHeadless and then applies HTTP-specific
// behavior: auth cookie, remember-me cookie/session, registration redirect,
// and safe backURL resolution.
func PostAuth(ctx context.Context, w http.ResponseWriter, r *http.Request, email string, backURL string, deps PostAuthDeps) (*PostAuthResult, error) {
	hooks := deps.Hooks
	options := deps.Options
	if options.UserIp == "" {
		options.UserIp = req.GetIP(r)
	}
	if options.UserAgent == "" {
		options.UserAgent = r.UserAgent()
	}

	headless, err := PostAuthHeadless(ctx, email, options, hooks, deps.Logger)
	if err != nil {
		return nil, err
	}

	// Auth cookie.
	cookieSetter := deps.AuthCookieSet
	if hooks.SetAuthCookie != nil {
		cookieSetter = hooks.SetAuthCookie
	}
	if cookieSetter != nil && headless.Token != "" {
		cookieSetter(w, r, headless.Token)
	}

	// Remember-me: marked long-lived session + second cookie, only when
	// enabled AND the user opted in (`remember=true`).
	// Note: opt-in reads the form field — JSON-body login endpoints can't
	// trigger it unless callers also forward the field.
	if deps.RememberMeEnabled && hooks.IssueRememberSession != nil && headless.UserID != "" &&
		(r.FormValue("remember") == "true" || r.FormValue("remember") == "on") {
		rs, rErr := hooks.IssueRememberSession(ctx, headless.UserID, options)
		if rErr == nil && rs != nil && rs.GetKey() != "" {
			days := deps.RememberMeDays
			if days <= 0 {
				days = 30
			}
			name := deps.RememberCookieName
			if name == "" {
				name = utils.DefaultRememberCookieName
			}
			utils.RememberCookieSet(w, name, rs.GetKey(), days, deps.SecureCookies)
		} else if deps.Logger != nil {
			deps.Logger.Error("post-auth: remember session issue failed",
				slog.Any("error", rErr))
		}
	}

	// Redirect: the incomplete-registration gate is mandatory — it runs
	// first so a user-supplied backURL cannot bypass required profile
	// completion. Then safe backURL; then hook; else root.
	redirect := "/"
	if headless.NeedsRegistration {
		redirect = deps.Endpoint + "/register"
	} else if utils.IsSafeBackURL(backURL, r.Host) {
		redirect = backURL
	} else if hooks.RedirectURL != nil {
		if u := hooks.RedirectURL(ctx, headless.UserID); u != "" {
			redirect = u
		}
	}

	return &PostAuthResult{
		UserID:            headless.UserID,
		Token:             headless.Token,
		Redirect:          redirect,
		Session:           headless.Session,
		NeedsRegistration: headless.NeedsRegistration,
	}, nil
}

// IsPostAuthStage reports whether err belongs to the given pipeline stage.
func IsPostAuthStage(err error, stage types.PostAuthStage) bool {
	got, ok := types.PostAuthErrorStage(err)
	return ok && got == stage
}
