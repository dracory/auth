package auth

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/dracory/auth/internal/links"
	"github.com/dracory/auth/middlewares"
	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
)

// Auth defines the structure for the authentication
type authImplementation struct {
	endpoint string

	// enableRegistration enables the registration page and endpoint
	enableRegistration bool

	// urlRedirectOnSuccess the endpoint to return to on success
	urlRedirectOnSuccess string

	// ===== START: shared by all implementations
	funcLayout              func(w http.ResponseWriter, r *http.Request, title string, body string, options types.LayoutOptions) string
	themeCSS                string
	customCSS               string
	brandName               string
	brandTagline            string
	brandLogoURL            string
	loginAlternatives       []types.LoginAlternative
	pageOptions             types.PageOptions
	legalLinks              types.LegalLinks
	funcTemporaryKeyGet     func(key string) (value string, err error)
	funcTemporaryKeySet     func(key string, value string, expiresSeconds int) (err error)
	funcTemporaryKeyDelete  func(key string) (err error)
	funcUserExists          func(ctx context.Context, email string, options types.UserAuthOptions) (bool, error)
	funcSessionCreate       func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error)
	funcSessionCreateSet    bool // tracks an explicitly-set hook (precedence over store-derived default)
	funcEmailEnqueue        func(ctx context.Context, deliveryKey string) error
	postAuthHooks           types.PostAuthHooks
	rememberMeEnabled       bool
	rememberMeDays          int
	rememberCookieName      string
	sessionStore            types.SessionStoreInterface
	funcUserFindByAuthToken func(ctx context.Context, token string, options types.UserAuthOptions) (userID string, err error)
	funcUserLogout          func(ctx context.Context, userID string, options types.UserAuthOptions) (err error)
	funcUserStoreAuthToken  func(ctx context.Context, token string, userID string, options types.UserAuthOptions) error
	funcUserEmailGet        func(ctx context.Context, userID string, options types.UserAuthOptions) (email string, err error)
	funcUserProfileUpdate   func(ctx context.Context, userID string, firstName string, lastName string, options types.UserAuthOptions) (err error)
	userCreationPolicy      types.UserCreationPolicy
	funcEmailCaptured       func(ctx context.Context, email string, verified bool, options types.UserAuthOptions) (err error)
	// ===== END: shared by all implementations

	// ===== START: username(email) and password options
	enableVerification               bool
	disablePasswordRestore           bool
	funcEmailTemplatePasswordRestore func(ctx context.Context, userID string, passwordRestoreLink string, options types.UserAuthOptions) string // optional
	funcEmailTemplateRegisterCode    func(ctx context.Context, email string, registerLink string, options types.UserAuthOptions) string         // optional
	funcEmailSend                    func(ctx context.Context, userID string, emailSubject string, emailBody string) (err error)
	funcUserLogin                    func(ctx context.Context, username string, password string, options types.UserAuthOptions) (userID string, err error)
	funcUserPasswordChange           func(ctx context.Context, username string, newPassword string, options types.UserAuthOptions) (err error)
	funcUserRegister                 func(ctx context.Context, username string, password string, firstName string, lastName string, options types.UserAuthOptions) (err error)
	funcUserFindByUsername           func(ctx context.Context, username string, firstName string, lastName string, options types.UserAuthOptions) (userID string, err error)
	passwordStrength                 *types.PasswordStrengthConfig
	// ===== END: username(email) and password options

	// ===== START: otp options
	otp                              bool
	otpFuncUserFindByEmail           func(ctx context.Context, email string, options types.UserAuthOptions) (userID string, err error)
	otpFuncEmailTemplateLoginCode    func(ctx context.Context, email string, loginLink string, options types.UserAuthOptions) string    // optional
	otpFuncEmailTemplateRegisterCode func(ctx context.Context, email string, registerLink string, options types.UserAuthOptions) string // optional
	otpFuncEmailSend                 func(ctx context.Context, email string, emailSubject string, emailBody string) (err error)
	otpFuncUserRegister              func(ctx context.Context, email string, firstName string, lastName string, options types.UserAuthOptions) (err error)
	// ===== END: otp options

	// ===== START: rate limiting
	disableRateLimit   bool
	funcCheckRateLimit func(ip string, endpoint string) (allowed bool, retryAfter time.Duration, err error)
	rateLimiter        *utils.InMemoryRateLimiter
	rateLimits         map[string]int
	emailSendThrottle  utils.EmailSendThrottle
	// ===== END: rate limiting

	// ===== START: cookie config
	cookieConfig CookieConfig
	cookieName   string
	useCookies   bool
	// ===== END: cookie config

	// ===== START: CSRF Protection
	enableCSRFProtection  bool
	csrfSecret            string
	funcCSRFTokenGenerate func(r *http.Request) string
	funcCSRFTokenValidate func(r *http.Request) bool
	// ===== END: CSRF Protection

	// ===== START: impersonation
	enableImpersonation    bool
	funcCanImpersonate     func(ctx context.Context, adminUserID string, targetUserID string) (bool, error)
	funcImpersonationStart func(ctx context.Context, adminUserID string, targetUserID string) error
	funcImpersonationStop  func(ctx context.Context, adminUserID string, targetUserID string) error
	// ===== END: impersonation

	// ===== START: AuthKnight options
	authKnight                    bool
	authKnightFuncUserFindByEmail func(ctx context.Context, email string, options types.UserAuthOptions) (userID string, err error)
	authKnightFuncUserRegister    func(ctx context.Context, email string, firstName string, lastName string, options types.UserAuthOptions) (userID string, err error)
	authKnightFuncRedirectURL     func(ctx context.Context, userID string) string
	authKnightHTTPTimeout         time.Duration
	// ===== END: AuthKnight options

	// labelUsername   string
	useLocalStorage bool
	logger          *slog.Logger

	observabilityHooks types.ObservabilityHooks
}

func (a authImplementation) GetEndpoint() string {
	return a.endpoint
}

func (a *authImplementation) SetEndpoint(endpoint string) {
	a.endpoint = endpoint
}

func (a authImplementation) GetLayout() func(w http.ResponseWriter, r *http.Request, title string, body string, options types.LayoutOptions) string {
	return a.funcLayout
}

func (a *authImplementation) SetLayout(layout func(w http.ResponseWriter, r *http.Request, title string, body string, options types.LayoutOptions) string) {
	a.funcLayout = layout
}

// GetThemeCSS returns the optional theme stylesheet URL. Accessed by UI
// pages through an optional interface so AuthSharedInterface stays stable.
func (a authImplementation) GetThemeCSS() string { return a.themeCSS }

// SetThemeCSS sets the optional theme stylesheet URL.
func (a *authImplementation) SetThemeCSS(css string) { a.themeCSS = css }

// GetCustomCSS returns the optional inline CSS overrides.
func (a authImplementation) GetCustomCSS() string { return a.customCSS }

// SetCustomCSS sets the optional inline CSS overrides.
func (a *authImplementation) SetCustomCSS(css string) { a.customCSS = css }

// GetBrandName returns the optional brand name rendered above built-in
// login cards. Accessed through an optional interface.
func (a authImplementation) GetBrandName() string { return a.brandName }

// SetBrandName sets the optional brand name.
func (a *authImplementation) SetBrandName(v string) { a.brandName = v }

// GetBrandTagline returns the optional tagline under the brand name.
func (a authImplementation) GetBrandTagline() string { return a.brandTagline }

// SetBrandTagline sets the optional brand tagline.
func (a *authImplementation) SetBrandTagline(v string) { a.brandTagline = v }

// GetBrandLogoURL returns the optional logo image URL.
func (a authImplementation) GetBrandLogoURL() string { return a.brandLogoURL }

// SetBrandLogoURL sets the optional logo image URL.
func (a *authImplementation) SetBrandLogoURL(v string) { a.brandLogoURL = v }

// GetLoginAlternatives returns cross-links to sibling login methods.
func (a authImplementation) GetLoginAlternatives() []types.LoginAlternative {
	return a.loginAlternatives
}

// SetLoginAlternatives sets cross-links to sibling login methods.
func (a *authImplementation) SetLoginAlternatives(v []types.LoginAlternative) {
	a.loginAlternatives = v
}

// GetPageOptions returns the per-page copy customization for the
// built-in pages. Accessed through an optional interface.
func (a authImplementation) GetPageOptions() types.PageOptions {
	return a.pageOptions
}

// SetPageOptions replaces the whole per-page customization aggregate in
// one call.
func (a *authImplementation) SetPageOptions(v types.PageOptions) {
	a.pageOptions = v
}

// SetLoginPageOptions sets the customization for the password login page.
func (a *authImplementation) SetLoginPageOptions(v types.LoginPageOptions) {
	a.pageOptions.Login = v
}

// SetLoginOtpPageOptions sets the customization for the OTP login page.
func (a *authImplementation) SetLoginOtpPageOptions(v types.OtpPageOptions) {
	a.pageOptions.LoginOtp = v
}

// SetLoginCodeVerifyPageOptions sets the customization for the login
// code-verification page.
func (a *authImplementation) SetLoginCodeVerifyPageOptions(v types.CodeVerifyPageOptions) {
	a.pageOptions.LoginCodeVerify = v
}

// SetRegisterPageOptions sets the customization shared by the register
// page variants.
func (a *authImplementation) SetRegisterPageOptions(v types.RegisterPageOptions) {
	a.pageOptions.Register = v
}

// SetRegisterCodeVerifyPageOptions sets the customization for the
// register code-verification page.
func (a *authImplementation) SetRegisterCodeVerifyPageOptions(v types.CodeVerifyPageOptions) {
	a.pageOptions.RegisterCodeVerify = v
}

// SetMagicLinkPageOptions sets the customization for the magic-link
// login page.
func (a *authImplementation) SetMagicLinkPageOptions(v types.MagicLinkPageOptions) {
	a.pageOptions.MagicLink = v
}

// SetPasswordRestorePageOptions sets the customization for the password
// restore page.
func (a *authImplementation) SetPasswordRestorePageOptions(v types.PasswordRestorePageOptions) {
	a.pageOptions.PasswordRestore = v
}

// SetPasswordResetPageOptions sets the customization for the password
// reset page.
func (a *authImplementation) SetPasswordResetPageOptions(v types.PasswordResetPageOptions) {
	a.pageOptions.PasswordReset = v
}

// SetLogoutPageOptions sets the customization for the logout page.
func (a *authImplementation) SetLogoutPageOptions(v types.LogoutPageOptions) {
	a.pageOptions.Logout = v
}

// GetLegalLinks returns the global Terms/Privacy links rendered under
// the form on login/register-type pages. Accessed through an optional
// interface.
func (a authImplementation) GetLegalLinks() types.LegalLinks {
	return a.legalLinks
}

// SetLegalLinks sets the global Terms/Privacy links.
func (a *authImplementation) SetLegalLinks(v types.LegalLinks) {
	a.legalLinks = v
}

func (a authImplementation) IsRegistrationEnabled() bool {
	return a.enableRegistration
}

func (a authImplementation) IsOtp() bool {
	return a.otp
}

func (a authImplementation) IsVerificationEnabled() bool {
	return a.enableVerification
}

// GetDisablePasswordRestore reports whether the password restore/reset
// flow is disabled. Accessed through an optional interface so
// AuthSharedInterface stays stable.
func (a authImplementation) GetDisablePasswordRestore() bool {
	return a.disablePasswordRestore
}

// GetLogger returns the configured structured logger for this Auth instance.
// If no logger was explicitly provided, it falls back to slog.Default().
// Under normal library usage this method always returns a non-nil *slog.Logger.
func (a authImplementation) GetLogger() *slog.Logger {
	if a.logger != nil {
		return a.logger
	}
	return slog.Default()
}

// SetLogger allows overriding the internal logger used by the Auth instance.
// This is useful for integrating with application logging systems or for testing.
func (a *authImplementation) SetLogger(logger *slog.Logger) {
	a.logger = logger
}

// GetObservabilityHooks returns the configured observability hooks for this Auth instance.
// If no hooks were explicitly provided, it falls back to NoopObservabilityHooks.
// Under normal library usage this method always returns a non-nil types.ObservabilityHooks.
func (a authImplementation) GetObservabilityHooks() types.ObservabilityHooks {
	if a.observabilityHooks == nil {
		return types.NoopObservabilityHooks{}
	}
	return a.observabilityHooks
}

// SetObservabilityHooks allows overriding the internal observability hooks used by the Auth instance.
// This is useful for integrating with application observability systems or for testing.
func (a *authImplementation) SetObservabilityHooks(hooks types.ObservabilityHooks) {
	a.observabilityHooks = hooks
}

// GetCurrentUserID returns the authenticated user ID stored in the request
// context, or an empty string if no user ID is attached.
func (a authImplementation) GetCurrentUserID(r *http.Request) string {
	authenticatedUserID := r.Context().Value(types.AuthenticatedUserID{})
	if authenticatedUserID == nil {
		return ""
	}
	return authenticatedUserID.(string)
}

// GetUseCookies returns whether the Auth instance uses cookies for authentication.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetUseCookies() bool {
	return a.useCookies
}

// GetFuncUserFindByAuthToken returns the function used to find a user by authentication token.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserFindByAuthToken() func(ctx context.Context, token string, options types.UserAuthOptions) (string, error) {
	return a.funcUserFindByAuthToken
}

// SetUseCookies allows overriding whether the Auth instance uses cookies for authentication.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetUseCookies(useCookies bool) {
	a.useCookies = useCookies
}

// GetCookieName returns the cookie name used by the Auth instance.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetCookieName() string {
	if a.cookieName != "" {
		return a.cookieName
	}
	return types.CookieName
}

// SetCookieName allows overriding the cookie name used by the Auth instance.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetCookieName(name string) {
	a.cookieName = name
}

// SetFuncUserFindByAuthToken allows overriding the function used to find a user by authentication token.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserFindByAuthToken(fn func(ctx context.Context, token string, options types.UserAuthOptions) (string, error)) {
	a.funcUserFindByAuthToken = fn
}

// GetFuncUserEmailGet returns the optional function used to resolve a
// user's email by ID. Used to display the verified email on the
// authenticated registration-completion form. Accessed through an
// optional interface so AuthSharedInterface stays stable.
func (a authImplementation) GetFuncUserEmailGet() func(ctx context.Context, userID string, options types.UserAuthOptions) (string, error) {
	return a.funcUserEmailGet
}

// SetFuncUserEmailGet sets the optional user-email lookup function.
func (a *authImplementation) SetFuncUserEmailGet(fn func(ctx context.Context, userID string, options types.UserAuthOptions) (string, error)) {
	a.funcUserEmailGet = fn
}

// GetFuncUserProfileUpdate returns the optional function used to persist
// the registration-completion form (first/last name) for an existing
// authenticated user — e.g. one created implicitly by an OTP or
// magic-link login whose email is already verified. Names arrive raw —
// escape at render.
func (a authImplementation) GetFuncUserProfileUpdate() func(ctx context.Context, userID string, firstName string, lastName string, options types.UserAuthOptions) error {
	return a.funcUserProfileUpdate
}

// SetFuncUserProfileUpdate sets the optional profile-update function.
func (a *authImplementation) SetFuncUserProfileUpdate(fn func(ctx context.Context, userID string, firstName string, lastName string, options types.UserAuthOptions) error) {
	a.funcUserProfileUpdate = fn
}

// GetUserCreationPolicy returns when verified-email flows create the user
// record — CreateUserOnAuth (default) or CreateUserOnRegister. Accessed
// through an optional interface so AuthSharedInterface stays stable.
func (a authImplementation) GetUserCreationPolicy() types.UserCreationPolicy {
	return a.userCreationPolicy
}

// SetUserCreationPolicy sets the user-creation policy.
func (a *authImplementation) SetUserCreationPolicy(p types.UserCreationPolicy) {
	a.userCreationPolicy = p
}

// GetFuncEmailCaptured returns the optional hook called when an email is
// submitted (verified=false) and again when it is verified (verified=true) —
// the package's lead-capture hook that does not require a users-table row.
func (a authImplementation) GetFuncEmailCaptured() func(ctx context.Context, email string, verified bool, options types.UserAuthOptions) error {
	return a.funcEmailCaptured
}

// SetFuncEmailCaptured sets the optional email-capture hook.
func (a *authImplementation) SetFuncEmailCaptured(fn func(ctx context.Context, email string, verified bool, options types.UserAuthOptions) error) {
	a.funcEmailCaptured = fn
}

// GetDisableRateLimit returns whether the Auth instance disables rate limiting.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetDisableRateLimit() bool {
	return a.disableRateLimit
}

// SetDisableRateLimit allows overriding whether the Auth instance disables rate limiting.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetDisableRateLimit(disable bool) {
	a.disableRateLimit = disable
}

// GetEmailSendThrottleConfig returns the per-email send-throttle config.
// Accessed by the send flows through an optional interface so
// AuthSharedInterface stays stable.
func (a authImplementation) GetEmailSendThrottleConfig() utils.EmailSendThrottle {
	return a.emailSendThrottle
}

// SetEmailSendThrottleConfig allows overriding the per-email send-throttle
// config (e.g. utils.EmailSendThrottle{MaxSends: 1, WindowSeconds: 300}
// for one send per 5 minutes).
func (a *authImplementation) SetEmailSendThrottleConfig(cfg utils.EmailSendThrottle) {
	a.emailSendThrottle = cfg
}

// GetPasswordStrength returns the password strength configuration for the Auth instance.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetPasswordStrength() *types.PasswordStrengthConfig {
	return a.passwordStrength
}

// SetPasswordStrength allows overriding the password strength configuration for the Auth instance.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetPasswordStrength(cfg *types.PasswordStrengthConfig) {
	a.passwordStrength = cfg
}

// GetFuncUserLogin returns the function used to authenticate a user by username and password.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserLogin() func(ctx context.Context, username, password string, options types.UserAuthOptions) (string, error) {
	return a.funcUserLogin
}

// SetFuncUserLogin allows overriding the function used to authenticate a user by username and password.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserLogin(fn func(ctx context.Context, username, password string, options types.UserAuthOptions) (string, error)) {
	a.funcUserLogin = fn
}

// GetOtpUserRegister returns the function used to register a user without a password.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetOtpUserRegister() func(ctx context.Context, email, firstName, lastName string, options types.UserAuthOptions) error {
	return a.otpFuncUserRegister
}

// SetOtpUserRegister allows overriding the function used to register a user without a password.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetOtpUserRegister(fn func(ctx context.Context, email, firstName, lastName string, options types.UserAuthOptions) error) {
	a.otpFuncUserRegister = fn
}

// GetFuncUserRegister returns the function used to register a user.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserRegister() func(ctx context.Context, username, password, firstName, lastName string, options types.UserAuthOptions) error {
	return a.funcUserRegister
}

// SetFuncUserRegister allows overriding the function used to register a user.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserRegister(fn func(ctx context.Context, username, password, firstName, lastName string, options types.UserAuthOptions) error) {
	a.funcUserRegister = fn
}

// GetFuncUserPasswordChange returns the function used to change a user's password.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserPasswordChange() func(ctx context.Context, userID, password string, options types.UserAuthOptions) error {
	return a.funcUserPasswordChange
}

// SetFuncUserPasswordChange allows overriding the function used to change a user's password.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserPasswordChange(fn func(ctx context.Context, userID, password string, options types.UserAuthOptions) error) {
	a.funcUserPasswordChange = fn
}

// GetFuncUserLogout returns the function used to log out a user.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserLogout() func(ctx context.Context, userID string, options types.UserAuthOptions) error {
	return a.funcUserLogout
}

// SetFuncUserLogout allows overriding the function used to log out a user.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserLogout(fn func(ctx context.Context, userID string, options types.UserAuthOptions) error) {
	a.funcUserLogout = fn
}

// GetOtpUserFindByEmail returns the function used to find a user by email for otp authentication.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetOtpUserFindByEmail() func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
	return a.otpFuncUserFindByEmail
}

// SetOtpUserFindByEmail allows overriding the function used to find a user by email for otp authentication.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetOtpUserFindByEmail(fn func(ctx context.Context, email string, options types.UserAuthOptions) (string, error)) {
	a.otpFuncUserFindByEmail = fn
}

// GetOtpFuncEmailTemplateLoginCode returns the function used to generate the email template for login code.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetOtpFuncEmailTemplateLoginCode() func(ctx context.Context, email string, loginLink string, options types.UserAuthOptions) string {
	return a.otpFuncEmailTemplateLoginCode
}

// SetOtpFuncEmailTemplateLoginCode allows overriding the function used to generate the email template for login code.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetOtpFuncEmailTemplateLoginCode(fn func(ctx context.Context, email string, loginLink string, options types.UserAuthOptions) string) {
	a.otpFuncEmailTemplateLoginCode = fn
}

// GetOtpFuncEmailTemplateRegisterCode returns the function used to generate the email template for register code.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetOtpFuncEmailTemplateRegisterCode() func(ctx context.Context, email string, registerLink string, options types.UserAuthOptions) string {
	return a.otpFuncEmailTemplateRegisterCode
}

// SetOtpFuncEmailTemplateRegisterCode allows overriding the function used to generate the email template for register code.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetOtpFuncEmailTemplateRegisterCode(fn func(ctx context.Context, email string, registerLink string, options types.UserAuthOptions) string) {
	a.otpFuncEmailTemplateRegisterCode = fn
}

// GetOtpFuncEmailSend returns the function used to send an email.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetOtpFuncEmailSend() func(ctx context.Context, email string, emailSubject string, emailBody string) error {
	return a.otpFuncEmailSend
}

// SetOtpFuncEmailSend allows overriding the function used to send an email.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetOtpFuncEmailSend(fn func(ctx context.Context, email string, emailSubject string, emailBody string) error) {
	a.otpFuncEmailSend = fn
}

// GetFuncUserFindByUsername returns the function used to find a user by username.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserFindByUsername() func(ctx context.Context, username, firstName, lastName string, options types.UserAuthOptions) (string, error) {
	return a.funcUserFindByUsername
}

// SetFuncUserFindByUsername allows overriding the function used to find a user by username.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserFindByUsername(fn func(ctx context.Context, username, firstName, lastName string, options types.UserAuthOptions) (string, error)) {
	a.funcUserFindByUsername = fn
}

// GetFuncEmailTemplatePasswordRestore returns the function used to generate the email template for password restore.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncEmailTemplatePasswordRestore() func(ctx context.Context, userID string, passwordRestoreLink string, options types.UserAuthOptions) string {
	return a.funcEmailTemplatePasswordRestore
}

// SetFuncEmailTemplatePasswordRestore allows overriding the function used to generate the email template for password restore.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncEmailTemplatePasswordRestore(fn func(ctx context.Context, userID string, passwordRestoreLink string, options types.UserAuthOptions) string) {
	a.funcEmailTemplatePasswordRestore = fn
}

// GetFuncEmailTemplateRegisterCode returns the function used to generate the email template for register code.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncEmailTemplateRegisterCode() func(ctx context.Context, email string, registerLink string, options types.UserAuthOptions) string {
	return a.funcEmailTemplateRegisterCode
}

// SetFuncEmailTemplateRegisterCode allows overriding the function used to generate the email template for register code.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncEmailTemplateRegisterCode(fn func(ctx context.Context, email string, registerLink string, options types.UserAuthOptions) string) {
	a.funcEmailTemplateRegisterCode = fn
}

// GetFuncEmailSend returns the function used to send an email.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncEmailSend() func(ctx context.Context, userID, emailSubject, emailBody string) error {
	return a.funcEmailSend
}

// SetFuncEmailSend allows overriding the function used to send an email.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncEmailSend(fn func(ctx context.Context, userID, emailSubject, emailBody string) error) {
	a.funcEmailSend = fn
}

// GetFuncUserStoreAuthToken returns the function used to store an authentication token for a user.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncUserStoreAuthToken() func(ctx context.Context, token, userID string, options types.UserAuthOptions) error {
	return a.funcUserStoreAuthToken
}

// SetFuncUserStoreAuthToken allows overriding the function used to store an authentication token for a user.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncUserStoreAuthToken(fn func(ctx context.Context, token, userID string, options types.UserAuthOptions) error) {
	a.funcUserStoreAuthToken = fn
}

// SetAuthCookie sets the authentication cookie.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) SetAuthCookie(w http.ResponseWriter, r *http.Request, token string) {
	a.setAuthCookie(w, r, token)
}

// RemoveAuthCookie removes the authentication cookie.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) RemoveAuthCookie(w http.ResponseWriter, r *http.Request) {
	a.removeAuthCookie(w, r)
}

// AuthenticateViaUsername authenticates a user via username.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) AuthenticateViaUsername(w http.ResponseWriter, r *http.Request, email, firstName, lastName string) {
	a.authenticateViaUsername(w, r, email, firstName, lastName)
}

// GetFuncTemporaryKeyGet returns the function used to get a temporary key.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncTemporaryKeyGet() func(key string) (string, error) {
	return a.funcTemporaryKeyGet
}

// SetFuncTemporaryKeyGet allows overriding the function used to get a temporary key.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncTemporaryKeyGet(fn func(key string) (string, error)) {
	a.funcTemporaryKeyGet = fn
}

// GetFuncTemporaryKeySet returns the function used to set a temporary key.
// This is useful for integrating with application authentication systems or for testing.
func (a authImplementation) GetFuncTemporaryKeySet() func(key string, value string, expiresSeconds int) error {
	return a.funcTemporaryKeySet
}

// SetFuncTemporaryKeySet allows overriding the function used to set a temporary key.
// This is useful for integrating with application authentication systems or for testing.
func (a *authImplementation) SetFuncTemporaryKeySet(fn func(key string, value string, expiresSeconds int) error) {
	a.funcTemporaryKeySet = fn
}

// GetFuncTemporaryKeyDelete returns the function used to delete a temporary
// key. Optional — when nil, verify flows fall back to the "empty value, 0
// expiry" convention for invalidating consumed codes.
func (a authImplementation) GetFuncTemporaryKeyDelete() func(key string) error {
	return a.funcTemporaryKeyDelete
}

// SetFuncTemporaryKeyDelete allows configuring the function used to delete a
// temporary key.
func (a *authImplementation) SetFuncTemporaryKeyDelete(fn func(key string) error) {
	a.funcTemporaryKeyDelete = fn
}

// GetFuncUserExists returns the optional function used to check whether a
// user exists for an email. When configured, the password login flow calls
// it before FuncUserLogin so unknown emails get a dummy password compare
// (timing anti-enumeration).
func (a authImplementation) GetFuncUserExists() func(ctx context.Context, email string, options types.UserAuthOptions) (bool, error) {
	return a.funcUserExists
}

// SetFuncUserExists allows configuring the function used to check whether a
// user exists for an email.
func (a *authImplementation) SetFuncUserExists(fn func(ctx context.Context, email string, options types.UserAuthOptions) (bool, error)) {
	a.funcUserExists = fn
}

// GetSessionStore returns the optional session store. When configured, the
// module can create/find/revoke sessions (password-reset invalidation,
// remember-me rotation, logout-all) through the minimal
// types.SessionStoreInterface — the app adapts its own store.
// Note: staged API — nothing consumes the store yet; session consumers land
// with the post-auth pipeline and remember-me increments.
func (a authImplementation) GetSessionStore() types.SessionStoreInterface {
	return a.sessionStore
}

// SetSessionStore sets the session store used for session-backed auth. It
// also installs a default FuncSessionCreate derived from the store UNLESS
// an explicit hook was already set — call order never overrides an
// explicit SetFuncSessionCreate.
func (a *authImplementation) SetSessionStore(store types.SessionStoreInterface) {
	a.sessionStore = store
	if a.funcSessionCreateSet {
		return // explicit hook always wins, regardless of setter order
	}
	if store == nil {
		a.funcSessionCreate = nil // clear derived hook on reset
		return
	}
	a.funcSessionCreate = defaultSessionCreate(store)
}

// DefaultSessionTTL is the lifetime of sessions minted by the
// store-derived FuncSessionCreate (remember-me issues longer-lived
// sessions via its own hook).
const DefaultSessionTTL = 2 * time.Hour

// defaultSessionCreate builds the store-derived session-create hook: mint
// a session via the store's concrete type, stamp expiry + ip/user-agent,
// persist, return it.
func defaultSessionCreate(store types.SessionStoreInterface) func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
	return func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
		s := store.NewSession()
		s.SetUserID(userID)
		s.SetExpiresAt(time.Now().Add(DefaultSessionTTL))
		s.SetValue("ip", options.UserIp)
		s.SetValue("user_agent", options.UserAgent)
		if err := store.SessionCreate(ctx, s); err != nil {
			return nil, err
		}
		return s, nil
	}
}

// GetRememberMeEnabled reports whether remember-me sessions may be issued
// on login (the pipeline checks it together with the user's opt-in).
func (a authImplementation) GetRememberMeEnabled() bool {
	return a.rememberMeEnabled
}

// SetRememberMeEnabled toggles remember-me session issuing on login.
func (a *authImplementation) SetRememberMeEnabled(enabled bool) {
	a.rememberMeEnabled = enabled
}

// GetRememberMeDays returns the remember-me session/cookie TTL in days
// (0 = package default of 30).
func (a authImplementation) GetRememberMeDays() int {
	return a.rememberMeDays
}

// SetRememberMeDays sets the remember-me session/cookie TTL in days.
func (a *authImplementation) SetRememberMeDays(days int) {
	a.rememberMeDays = days
}

// GetRememberCookieName returns the remember-me cookie name ("" = default).
func (a authImplementation) GetRememberCookieName() string {
	return a.rememberCookieName
}

// SetRememberCookieName sets the remember-me cookie name.
func (a *authImplementation) SetRememberCookieName(name string) {
	a.rememberCookieName = name
}

// GetSecureCookies reports whether auth cookies carry the Secure flag —
// the post-auth pipeline reuses it for the remember cookie.
func (a authImplementation) GetSecureCookies() bool {
	return a.cookieConfig.Secure == "yes"
}

// GetFuncSessionCreate returns the optional hook used to create a session
// for a user at login time. When set, the login success path prefers it
// over the legacy FuncUserStoreAuthToken token write.
func (a authImplementation) GetFuncSessionCreate() func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error) {
	return a.funcSessionCreate
}

// SetFuncSessionCreate allows configuring the session-create hook for apps
// that want full control without implementing SessionStoreInterface.
func (a *authImplementation) SetFuncSessionCreate(fn func(ctx context.Context, userID string, options types.UserAuthOptions) (types.SessionInterface, error)) {
	a.funcSessionCreate = fn
	a.funcSessionCreateSet = true
}

// GetFuncEmailEnqueue returns the optional queue-safe email enqueue hook.
// When set it is preferred over FuncEmailSend: send paths store
// "email:secret" under a delivery key and call this with only that key, so
// plaintext secrets never enter the task queue. The worker resolves the
// delivery via utils.ResolveDeliveryKey.
func (a authImplementation) GetFuncEmailEnqueue() func(ctx context.Context, deliveryKey string) error {
	return a.funcEmailEnqueue
}

// SetFuncEmailEnqueue allows configuring the queue-safe email enqueue hook.
func (a *authImplementation) SetFuncEmailEnqueue(fn func(ctx context.Context, deliveryKey string) error) {
	a.funcEmailEnqueue = fn
}

// GetPostAuthHooks returns the optional post-auth pipeline hooks shared by
// every login method's verify path (allowlist, find-or-create, active
// check, session create, cookie, redirect, register rules).
func (a authImplementation) GetPostAuthHooks() types.PostAuthHooks {
	return a.postAuthHooks
}

// SetPostAuthHooks configures the post-auth pipeline hooks.
func (a *authImplementation) SetPostAuthHooks(hooks types.PostAuthHooks) {
	a.postAuthHooks = hooks
}

// GetRateLimits returns a copy of the per-endpoint rate limit overrides
// (route name → max requests per window), e.g. {"login":5,"register":10}.
func (a authImplementation) GetRateLimits() map[string]int {
	out := make(map[string]int, len(a.rateLimits))
	for k, v := range a.rateLimits {
		out[k] = v
	}
	return out
}

// SetRateLimits configures per-endpoint rate limits keyed by route name
// ("login", "register", "code-verify", "callback"). Applied to the default
// in-memory limiter; DisableRateLimit still disables all limits globally.
// Precondition: call after construction when the internal limiter exists —
// if rateLimiter is nil the limits are stored but not applied.
func (a *authImplementation) SetRateLimits(limits map[string]int) {
	a.rateLimits = limits
	if a.rateLimiter == nil {
		return
	}
	for endpoint, max := range limits {
		a.rateLimiter.SetEndpointLimit(endpoint, max)
	}
}

// LinkApiLogin returns the API login endpoint URL.
func (a authImplementation) LinkApiLogin() string {
	return links.ApiLogin(a.endpoint)
}

// LinkApiLoginCodeVerify returns the API login code verify endpoint URL.
func (a authImplementation) LinkApiLoginCodeVerify() string {
	return links.ApiLoginCodeVerify(a.endpoint)
}

// LinkApiLogout returns the API logout endpoint URL.
func (a authImplementation) LinkApiLogout() string {
	return links.ApiLogout(a.endpoint)
}

// LinkApiRegister returns the API register endpoint URL.
func (a authImplementation) LinkApiRegister() string {
	return links.ApiRegister(a.endpoint)
}

// LinkApiRegisterCodeVerify returns the API register code verify endpoint URL.
func (a authImplementation) LinkApiRegisterCodeVerify() string {
	return links.ApiRegisterCodeVerify(a.endpoint)
}

// LinkApiPasswordRestore returns the API password restore endpoint URL.
func (a authImplementation) LinkApiPasswordRestore() string {
	return links.ApiPasswordRestore(a.endpoint)
}

// LinkApiPasswordReset returns the API password reset endpoint URL.
func (a authImplementation) LinkApiPasswordReset() string {
	return links.ApiPasswordReset(a.endpoint)
}

// LinkLogin returns the login page URL.
func (a authImplementation) LinkLogin() string {
	return links.Login(a.endpoint)
}

// LinkLoginCodeVerify returns the login code verify page URL.
func (a authImplementation) LinkLoginCodeVerify() string {
	return links.LoginCodeVerify(a.endpoint)
}

// LinkLogout returns the logout page URL.
func (a authImplementation) LinkLogout() string {
	return links.Logout(a.endpoint)
}

// LinkPasswordRestore returns the password restore page URL.
func (a authImplementation) LinkPasswordRestore() string {
	return links.PasswordRestore(a.endpoint)
}

// LinkPasswordReset - returns the password reset URL
func (a authImplementation) LinkPasswordReset(token string) string {
	return links.PasswordReset(a.endpoint) + "?t=" + token
}

// LinkRegister - returns the registration URL
func (a authImplementation) LinkRegister() string {
	return links.Register(a.endpoint)
}

// LinkRegisterCodeVerify - returns the registration code verification URL
func (a authImplementation) LinkRegisterCodeVerify() string {
	return links.RegisterCodeVerify(a.endpoint)
}

// LinkRedirectOnSuccess - returns the URL to where the user will be redirected after successful registration
func (a authImplementation) LinkRedirectOnSuccess() string {
	return a.urlRedirectOnSuccess
}

// RegistrationEnable - enables registration
func (a *authImplementation) RegistrationEnable() {
	a.enableRegistration = true
}

// RegistrationDisable - disables registration
func (a *authImplementation) RegistrationDisable() {
	a.enableRegistration = false
}

// WebAuthOrRedirectMiddleware returns a middleware that checks if the user is authenticated and redirects to the login page if not.
func (a *authImplementation) WebAuthOrRedirectMiddleware(next http.Handler) http.Handler {
	return middlewares.WebAuthOrRedirectMiddleware(next, a)
}

// ApiAuthOrErrorMiddleware returns a middleware that checks if the user is authenticated and returns an error if not.
func (a *authImplementation) ApiAuthOrErrorMiddleware(next http.Handler) http.Handler {
	return middlewares.ApiAuthOrErrorMiddleware(next, a)
}

// WebAppendUserIdIfExistsMiddleware returns a middleware that appends the user ID to the context if it exists.
func (a *authImplementation) WebAppendUserIdIfExistsMiddleware(next http.Handler) http.Handler {
	return middlewares.WebAppendUserIdIfExistsMiddleware(next, a)
}

// ======================================================================
// Impersonation
// ======================================================================

// IsImpersonationEnabled returns whether impersonation is enabled.
func (a authImplementation) IsImpersonationEnabled() bool {
	return a.enableImpersonation
}

// GetFuncCanImpersonate returns the function that checks if a user can impersonate another user.
func (a authImplementation) GetFuncCanImpersonate() func(ctx context.Context, adminUserID string, targetUserID string) (bool, error) {
	return a.funcCanImpersonate
}

// SetFuncCanImpersonate sets the function that checks if a user can impersonate another user.
func (a *authImplementation) SetFuncCanImpersonate(fn func(ctx context.Context, adminUserID string, targetUserID string) (bool, error)) {
	a.funcCanImpersonate = fn
}

// GetFuncImpersonationStart returns the function that starts an impersonation session.
func (a authImplementation) GetFuncImpersonationStart() func(ctx context.Context, adminUserID string, targetUserID string) error {
	return a.funcImpersonationStart
}

// SetFuncImpersonationStart sets the function that starts an impersonation session.
func (a *authImplementation) SetFuncImpersonationStart(fn func(ctx context.Context, adminUserID string, targetUserID string) error) {
	a.funcImpersonationStart = fn
}

// GetFuncImpersonationStop returns the function that stops an impersonation session.
func (a authImplementation) GetFuncImpersonationStop() func(ctx context.Context, adminUserID string, targetUserID string) error {
	return a.funcImpersonationStop
}

// SetFuncImpersonationStop sets the function that stops an impersonation session.
func (a *authImplementation) SetFuncImpersonationStop(fn func(ctx context.Context, adminUserID string, targetUserID string) error) {
	a.funcImpersonationStop = fn
}

// LinkApiImpersonateStart returns the API impersonate start endpoint URL.
func (a authImplementation) LinkApiImpersonateStart() string {
	return links.ApiImpersonateStart(a.endpoint)
}

// LinkApiImpersonateStop returns the API impersonate stop endpoint URL.
func (a authImplementation) LinkApiImpersonateStop() string {
	return links.ApiImpersonateStop(a.endpoint)
}

// ======================================================================
// AuthKnight
// ======================================================================

// IsAuthKnight returns whether AuthKnight is enabled.
func (a authImplementation) IsAuthKnight() bool {
	return a.authKnight
}

// GetAuthKnightUserFindByEmail returns the function that finds a user by email.
func (a authImplementation) GetAuthKnightUserFindByEmail() func(ctx context.Context, email string, options types.UserAuthOptions) (string, error) {
	return a.authKnightFuncUserFindByEmail
}

// SetAuthKnightUserFindByEmail sets the function that finds a user by email.
func (a *authImplementation) SetAuthKnightUserFindByEmail(fn func(ctx context.Context, email string, options types.UserAuthOptions) (string, error)) {
	a.authKnightFuncUserFindByEmail = fn
}

// GetAuthKnightUserRegister returns the function that registers a user.
func (a authImplementation) GetAuthKnightUserRegister() func(ctx context.Context, email, firstName, lastName string, options types.UserAuthOptions) (string, error) {
	return a.authKnightFuncUserRegister
}

// SetAuthKnightUserRegister sets the function that registers a user.
func (a *authImplementation) SetAuthKnightUserRegister(fn func(ctx context.Context, email, firstName, lastName string, options types.UserAuthOptions) (string, error)) {
	a.authKnightFuncUserRegister = fn
}

// GetAuthKnightRedirectURL returns the function that generates the redirect URL after authentication.
func (a authImplementation) GetAuthKnightRedirectURL() func(ctx context.Context, userID string) string {
	return a.authKnightFuncRedirectURL
}

// SetAuthKnightRedirectURL sets the function that generates the redirect URL after authentication.
func (a *authImplementation) SetAuthKnightRedirectURL(fn func(ctx context.Context, userID string) string) {
	a.authKnightFuncRedirectURL = fn
}

// GetAuthKnightHTTPTimeout returns the HTTP timeout for AuthKnight requests.
func (a authImplementation) GetAuthKnightHTTPTimeout() time.Duration {
	if a.authKnightHTTPTimeout > 0 {
		return a.authKnightHTTPTimeout
	}
	return 10 * time.Second
}

// SetAuthKnightHTTPTimeout sets the HTTP timeout for AuthKnight requests.
func (a *authImplementation) SetAuthKnightHTTPTimeout(d time.Duration) {
	a.authKnightHTTPTimeout = d
}

// LinkAuthKnightCallback returns the callback URL on this server
// that AuthKnight will redirect to after successful authentication.
func (a authImplementation) LinkAuthKnightCallback() string {
	return links.ApiAuthKnightCallback(a.endpoint)
}

// LinkAuthKnightLogin returns the AuthKnight-hosted login URL
// with back_url and next_url parameters set.
// Both parameters are URL-encoded.
func (a authImplementation) LinkAuthKnightLogin(backURL, nextURL string) string {
	return AuthKnightBaseURL + "/app/login?back_url=" + url.QueryEscape(backURL) + "&next_url=" + url.QueryEscape(nextURL)
}

// LinkAuthKnightRedirect builds the full AuthKnight login URL from the request.
// back_url is the cancel URL (scheme+host+endpoint), next_url is the callback URL
// (scheme+host+callback) where AuthKnight sends the once token.
func (a authImplementation) LinkAuthKnightRedirect(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if xfp := r.Header.Get("X-Forwarded-Proto"); xfp != "" {
		scheme = xfp
	}
	baseURL := scheme + "://" + r.Host
	cancelURL := baseURL + a.endpoint
	callbackURL := baseURL + a.LinkAuthKnightCallback()
	return a.LinkAuthKnightLogin(cancelURL, callbackURL)
}
