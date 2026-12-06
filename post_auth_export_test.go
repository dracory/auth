package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dracory/auth/internal/testutils"
	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
)

func TestExportedPostAuthHeadlessSuccess(t *testing.T) {
	session := utils.NewMemSession()
	session.SetKey("session-key")

	result, err := PostAuth(context.Background(), "u@example.com", types.UserAuthOptions{}, types.PostAuthHooks{
		EmailAllowed: func(ctx context.Context, email string) (bool, string) { return true, "" },
		UserFindByEmailOrCreate: func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
			return "user-1", nil
		},
		UserIsActive: func(ctx context.Context, userID string, options types.UserAuthOptions) bool { return true },
		SessionCreate: func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
			return session, nil
		},
		RegistrationComplete: func(ctx context.Context, userID string) (bool, error) { return false, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.UserID != "user-1" || result.Token != "session-key" || result.Session != session {
		t.Fatalf("unexpected result %#v", result)
	}
	if !result.NeedsRegistration {
		t.Fatal("expected NeedsRegistration")
	}
}

func TestExportedPostAuthHeadlessStagesErrors(t *testing.T) {
	tests := []struct {
		name  string
		hooks types.PostAuthHooks
		stage types.PostAuthStage
		msg   string
	}{
		{
			name: "email denied",
			hooks: types.PostAuthHooks{
				EmailAllowed: func(ctx context.Context, email string) (bool, string) { return false, "denied" },
			},
			stage: types.PostAuthStageEmailAllowed,
			msg:   "denied",
		},
		{
			name: "inactive",
			hooks: types.PostAuthHooks{
				UserFindByEmailOrCreate: func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
					return "user-1", nil
				},
				UserIsActive: func(ctx context.Context, userID string, options types.UserAuthOptions) bool { return false },
			},
			stage: types.PostAuthStageUserActive,
			msg:   types.MsgUserInactive,
		},
		{
			name: "session failure",
			hooks: types.PostAuthHooks{
				UserFindByEmailOrCreate: func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
					return "user-1", nil
				},
				SessionCreate: func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
					return nil, errors.New("store down")
				},
			},
			stage: types.PostAuthStageSessionCreate,
			msg:   types.MsgFailedToProcess,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := PostAuth(context.Background(), "u@example.com", types.UserAuthOptions{}, test.hooks)
			if err == nil || err.Error() != test.msg {
				t.Fatalf("expected public message %q, got %v", test.msg, err)
			}
			stage, ok := types.PostAuthErrorStage(err)
			if !ok || stage != test.stage {
				t.Fatalf("expected stage %q, got %q ok=%v", test.stage, stage, ok)
			}
		})
	}
}

func TestAuthenticateViaUsernamePostAuthNoCookieWhenUseCookiesFalse(t *testing.T) {
	a, err := NewUsernameAndPasswordAuth(testutils.NewUsernameAndPasswordConfigForTest())
	if err != nil {
		t.Fatal(err)
	}
	impl := a.(*authImplementation)
	impl.useCookies = false

	cookieHookCalled := false
	rememberHookCalled := false
	session := utils.NewMemSession()
	session.SetKey("token-only")
	impl.SetPostAuthHooks(types.PostAuthHooks{
		UserFindByEmailOrCreate: func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
			return "user-1", nil
		},
		SessionCreate: func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
			return session, nil
		},
		SetAuthCookie: func(w http.ResponseWriter, r *http.Request, token string) { cookieHookCalled = true },
		IssueRememberSession: func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
			rememberHookCalled = true
			return nil, nil
		},
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/login?remember=true", nil)
	impl.authenticateViaUsername(recorder, request, "u@example.com", "", "")

	if cookieHookCalled || rememberHookCalled {
		t.Fatalf("UseCookies=false invoked HTTP hooks: cookie=%v remember=%v", cookieHookCalled, rememberHookCalled)
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Fatalf("expected no Set-Cookie header, got %q", got)
	}
	if !strings.Contains(recorder.Body.String(), `"token":"token-only"`) {
		t.Fatalf("expected token response, got %q", recorder.Body.String())
	}
}

func TestExportedPostAuthHeadlessDoesNotWriteCookiesOrRedirect(t *testing.T) {
	cookieHookCalled := false
	redirectHookCalled := false
	rememberHookCalled := false
	result, err := PostAuth(context.Background(), "u@example.com", types.UserAuthOptions{}, types.PostAuthHooks{
		UserFindByEmailOrCreate: func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
			return "user-1", nil
		},
		SetAuthCookie: func(w http.ResponseWriter, r *http.Request, token string) { cookieHookCalled = true },
		RedirectURL:   func(ctx context.Context, userID string) string { redirectHookCalled = true; return "/x" },
		IssueRememberSession: func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
			rememberHookCalled = true
			return nil, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if cookieHookCalled || redirectHookCalled || rememberHookCalled {
		t.Fatalf("headless pipeline invoked HTTP hooks: cookie=%v redirect=%v remember=%v", cookieHookCalled, redirectHookCalled, rememberHookCalled)
	}
	if result.UserID != "user-1" {
		t.Fatalf("unexpected result %#v", result)
	}
}
