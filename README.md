# Auth

[![Tests Status](https://github.com/dracory/auth/actions/workflows/test.yml/badge.svg?branch=main)](https://github.com/dracory/auth/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/dracory/auth)](https://goreportcard.com/report/github.com/dracory/auth)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/dracory/auth)](https://pkg.go.dev/github.com/dracory/auth)

<img src="logo.jpg" width="100%" />

**Batteries-included authentication library for Go** with ready-to-use UI pages, API endpoints, and middleware. You bring your own database and email service—we handle the rest.

## 📖 Documentation

**[Read the full documentation](https://dracory.github.io/auth/)** — guides, feature docs, and peer comparisons (also browsable in [`docs/`](docs/index.html)).

## ✨ Features

- 🔐 **Four Composable Login Methods**
  - **Email OTP** - Otp verification codes
  - **Magic Link** - Single-use emailed sign-in links
  - **Username/Password** - Traditional authentication with password storage
  - **AuthKnight** - Delegated hosted login (external service verifies the user)
  - **Multi-method mux** - combine methods via `NewMultiMethodAuth`; custom methods via `types.Method`
  
- 🛡️ **Production-Grade Security**
  - **Structured error handling** with error codes (no internal details leaked)
  - **CSRF protection** via `dracory/csrf` integration
  - **Rate limiting** with per-IP/per-endpoint lockout
  - **Session invalidation** on password reset
  - **Constant-time password comparison** to prevent timing attacks
  - **Secure cookie defaults** (HttpOnly, SameSite, Secure on HTTPS)
  - **Input validation** and HTML escaping
  - **Structured logging** with `log/slog` for audit trails

- 🎨 **Complete UI Included**
  - Pre-built HTML pages (login, registration, password reset)
  - Bootstrap-styled and customizable
  - Works out of the box

- 🚀 **JSON API Endpoints**
  - Ready for SPAs and mobile apps
  - RESTful design
  - Comprehensive error handling

- 🧩 **Headless/API Composition**
  - Exported transport-neutral post-auth pipeline with machine-readable registration state
  - Exported AuthKnight once-token verifier behind a small provider interface
  - Exported rate-limit middleware for application-owned auth endpoints

- 🛡️ **Authentication Middleware**
  - `WebAuthOrRedirectMiddleware` - For web pages
  - `ApiAuthOrErrorMiddleware` - For API routes
  - `WebAppendUserIdIfExistsMiddleware` - Optional authentication

- 🎭 **Impersonation**
  - Opt-in administrator "login as" feature
  - Secure token swap with one-level chain guard
  - Audit hooks and observability integration

- 🔧 **Implementation Agnostic**
  - Works with any database (SQL, NoSQL, in-memory)
  - Bring your own email service
  - Callback-based architecture for maximum flexibility

- 🚦 **Built-in Rate Limiting**
  - Per-IP and per-endpoint limits on authentication endpoints
  - Sensible defaults (5 attempts per 15 minutes, 15-minute lockout)
  - Fully configurable or replaceable with a custom rate limiter
 
- ✅ **Production Ready**
  - 90.2% test coverage
  - 34 comprehensive test files
  - Battle-tested security practices
 

## 📦 Installation

```sh
go get github.com/dracory/auth
```

## 📁 Project Structure

The library is organized into focused packages: `types/` for configuration, `utils/` for utilities, `internal/` for implementation, and `examples/` for working applications.

For detailed information about the package organization, see [docs/project-structure.html](docs/project-structure.html).

## 🚀 Quick Start

### Choose Your Flow

<table>
<tr>
<th>AuthKnight (Recommended)</th>
<th>Otp</th>
<th>Username/Password</th>
</tr>
<tr>
<td>

```go
import (
  "github.com/dracory/auth"
  "github.com/dracory/auth/types"
)

auth, err := auth.NewAuthKnightAuth(
  types.ConfigAuthKnight{
    ConfigShared: types.ConfigShared{
      Endpoint: "/auth",
      UrlRedirectOnSuccess: "/dashboard",
      UseCookies: true,
      // ... implement callbacks
    },
    // ... AuthKnight-specific callbacks
  },
)
```

</td>
<td>

```go
import (
  "github.com/dracory/auth"
  "github.com/dracory/auth/types"
)

auth, err := auth.NewOtpAuth(
  types.ConfigOtp{
    Endpoint: "/auth",
    UrlRedirectOnSuccess: "/dashboard",
    UseCookies: true,
    // ... implement callbacks
  },
)
```

</td>
<td>

```go
import (
  "github.com/dracory/auth"
  "github.com/dracory/auth/types"
)

auth, err := auth.NewUsernameAndPasswordAuth(
  types.ConfigUsernameAndPassword{
    Endpoint: "/auth",
    UrlRedirectOnSuccess: "/dashboard",
    UseCookies: true,
    // ... implement callbacks
  },
)
```

</td>
</tr>
</table>

### Attach to Router

```go
mux := http.NewServeMux()

// Attach auth routes
mux.HandleFunc("/auth/", auth.Router().ServeHTTP)

// Public route
mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Welcome! <a href='" + auth.LinkLogin() + "'>Login</a>"))
})

// Protected route
mux.Handle("/dashboard", auth.WebAuthOrRedirectMiddleware(dashboardHandler))
```

### Get Current User

```go
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
    userID := auth.GetCurrentUserID(r)
    // Use userID to fetch user data from your database
    fmt.Fprintf(w, "Welcome, user %s!", userID)
}
```

## 📚 Complete Examples

### Otp Flow

#### Step 1: Implement Required Functions

```go
// Email sending
func emailSend(ctx context.Context, email string, subject string, body string) error {
    // Use your email service (SendGrid, AWS SES, SMTP, etc.)
    return yourEmailService.Send(email, subject, body)
}

// User lookup by email
func userFindByEmail(ctx context.Context, email string, options types.UserAuthOptions) (userID string, err error) {
    // Query your database
    user, err := db.Query("SELECT id FROM users WHERE email = ?", email)
    if err != nil {
        return "", err
    }
    return user.ID, nil
}

// User registration (optional, if EnableRegistration is true)
func userRegister(ctx context.Context, email string, firstName string, lastName string, options types.UserAuthOptions) error {
    // Insert into your database
    _, err := db.Exec("INSERT INTO users (email, first_name, last_name) VALUES (?, ?, ?)", 
        email, firstName, lastName)
    return err
}

// User logout
func userLogout(ctx context.Context, userID string, options types.UserAuthOptions) error {
    // Remove token from your session/cache store
    return sessionStore.Delete("auth_token_" + userID)
}

// Token storage
func userStoreAuthToken(ctx context.Context, token string, userID string, options types.UserAuthOptions) error {
    // Store in session/cache with expiration (e.g., 2 hours)
    return sessionStore.Set("auth_token_"+token, userID, 2*time.Hour)
}

// Token lookup
func userFindByAuthToken(ctx context.Context, token string, options types.UserAuthOptions) (userID string, err error) {
    // Retrieve from session/cache
    userID, err = sessionStore.Get("auth_token_" + token)
    return userID, err
}

// Temporary key storage (for verification codes)
func tempKeySet(key string, value string, expiresSeconds int) error {
    // Store temporarily (e.g., in Redis, cache, or database)
    return cacheStore.Set(key, value, time.Duration(expiresSeconds)*time.Second)
}

func tempKeyGet(key string) (value string, err error) {
    // Retrieve temporary key
    return cacheStore.Get(key)
}
```

#### Step 2: Configure Authentication

```go
authInstance, err := auth.NewOtpAuth(types.ConfigOtp{
    // Required
    Endpoint:                "/auth",
    UrlRedirectOnSuccess:    "/dashboard",
    UseCookies:              true, // OR UseLocalStorage: true
    FuncUserFindByAuthToken: userFindByAuthToken,
    FuncUserFindByEmail:     userFindByEmail,
    FuncUserLogout:          userLogout,
    FuncUserStoreAuthToken:  userStoreAuthToken,
    FuncEmailSend:           emailSend,
    FuncTemporaryKeyGet:     tempKeyGet,
    FuncTemporaryKeySet:     tempKeySet,
    
    // Optional
    EnableRegistration:           true,
    FuncUserRegister:             userRegister,
    FuncEmailTemplateLoginCode:   customLoginEmailTemplate,    // optional
    FuncEmailTemplateRegisterCode: customRegisterEmailTemplate, // optional
    FuncLayout:                   customPageLayout,             // optional
    DisableRateLimit:             false,                        // optional
    MaxLoginAttempts:             5,                            // optional
    LockoutDuration:              15 * time.Minute,             // optional
    FuncCheckRateLimit:           nil,                          // optional
})
```

#### Step 3: Setup Routes

```go
mux := http.NewServeMux()

// Auth routes
mux.HandleFunc("/auth/", authInstance.Router().ServeHTTP)

// Public routes
mux.HandleFunc("/", homeHandler)

// Protected routes (web)
mux.Handle("/dashboard", authInstance.WebAuthOrRedirectMiddleware(dashboardHandler))
mux.Handle("/profile", authInstance.WebAuthOrRedirectMiddleware(profileHandler))

// Protected routes (API)
mux.Handle("/api/data", authInstance.ApiAuthOrErrorMiddleware(apiDataHandler))

// Optional auth (works for both authenticated and guest users)
mux.Handle("/products", authInstance.WebAppendUserIdIfExistsMiddleware(productsHandler))

http.ListenAndServe(":8080", mux)
```

### Username/Password Flow

#### Step 1: Implement Required Functions

```go
// User login with password verification
func userLogin(ctx context.Context, username string, password string, options types.UserAuthOptions) (userID string, err error) {
    // Query database and verify password (use bcrypt or similar)
    user, err := db.Query("SELECT id, password_hash FROM users WHERE email = ?", username)
    if err != nil {
        return "", err
    }
    
    if !bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)) {
        return "", errors.New("invalid credentials")
    }
    
    return user.ID, nil
}

// User registration with password
func userRegister(ctx context.Context, username string, password string, firstName string, lastName string, options types.UserAuthOptions) error {
    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    
    // Insert into database
    _, err = db.Exec("INSERT INTO users (email, password_hash, first_name, last_name) VALUES (?, ?, ?, ?)",
        username, hashedPassword, firstName, lastName)
    return err
}

// User lookup by username
func userFindByUsername(ctx context.Context, username string, firstName string, lastName string, options types.UserAuthOptions) (userID string, err error) {
    // Query database (firstName and lastName used for password reset verification)
    user, err := db.Query("SELECT id FROM users WHERE email = ? AND first_name = ? AND last_name = ?",
        username, firstName, lastName)
    if err != nil {
        return "", err
    }
    return user.ID, nil
}

// Password change
func userPasswordChange(ctx context.Context, username string, newPassword string, options types.UserAuthOptions) error {
    // Hash new password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    
    // Update in database
    _, err = db.Exec("UPDATE users SET password_hash = ? WHERE email = ?", hashedPassword, username)
    return err
}

// Other functions same as passwordless (userLogout, userStoreAuthToken, etc.)
```

#### Step 2: Configure Authentication

```go
authInstance, err := auth.NewUsernameAndPasswordAuth(types.ConfigUsernameAndPassword{
    // Required
    Endpoint:                "/auth",
    UrlRedirectOnSuccess:    "/dashboard",
    UseCookies:              true,
    FuncUserFindByAuthToken: userFindByAuthToken,
    FuncUserFindByUsername:  userFindByUsername,
    FuncUserLogin:           userLogin,
    FuncUserLogout:          userLogout,
    FuncUserStoreAuthToken:  userStoreAuthToken,
    FuncEmailSend:           emailSend,
    FuncTemporaryKeyGet:     tempKeyGet,
    FuncTemporaryKeySet:     tempKeySet,
    
    // Optional
    EnableRegistration:               true,
    EnableVerification:               true, // Require email verification
    FuncUserRegister:                 userRegister,
    FuncUserPasswordChange:           userPasswordChange,
    FuncEmailTemplatePasswordRestore: customPasswordResetEmailTemplate, // optional
    FuncLayout:                       customPageLayout,                  // optional
    DisableRateLimit:                 false,                             // optional
    MaxLoginAttempts:                 5,                                  // optional
    LockoutDuration:                  15 * time.Minute,                   // optional
    FuncCheckRateLimit:               nil,                                // optional
})
```

### AuthKnight Flow

AuthKnight provides passwordless authentication via a hosted login page. The user authenticates on AuthKnight's site, and upon success is redirected back to your application with a verified email.

```go
authInstance, err := auth.NewAuthKnightAuth(types.ConfigAuthKnight{
    ConfigShared: types.ConfigShared{
        Endpoint:                "/auth",
        UrlRedirectOnSuccess:    "/dashboard",
        UseCookies:              true,
        EnableRegistration:      true,
        FuncUserFindByAuthToken: userFindByAuthToken,
        FuncUserLogout:          userLogout,
        FuncUserStoreAuthToken:  userStoreAuthToken,
        FuncTemporaryKeyGet:     tempKeyGet,
        FuncTemporaryKeySet:     tempKeySet,
    },
    FuncUserFindByEmail: userFindByEmail,
    FuncUserRegister:    userRegister,
})
```

For full configuration details, URL helpers, page behavior, and security notes, see [docs/authknight.html](docs/authknight.html).

## 🔌 Available Endpoints

Once configured, the following endpoints are automatically available:

### API Endpoints (JSON responses)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/api/login` | Initiate login (sends code for passwordless) |
| POST | `/auth/api/login-code-verify` | Verify passwordless login code |
| POST | `/auth/api/logout` | Logout user |
| POST | `/auth/api/register` | Initiate registration |
| POST | `/auth/api/register-code-verify` | Verify registration code |
| POST | `/auth/api/restore-password` | Request password reset |
| POST | `/auth/api/reset-password` | Complete password reset |
| POST | `/auth/api/impersonate/start` | Begin impersonating a user (requires config) |
| POST | `/auth/api/impersonate/stop` | Exit impersonation and return to admin session |
| GET | `/auth/api/authknight/callback` | AuthKnight redirect endpoint (receives `once` token) |

### Page Endpoints (HTML responses)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/auth/login` | Login page |
| GET | `/auth/login-code-verify` | Code verification page |
| GET | `/auth/logout` | Logout page |
| GET | `/auth/register` | Registration page |
| GET | `/auth/register-code-verify` | Registration verification page |
| GET | `/auth/password-restore` | Password restore request page |
| GET | `/auth/password-reset?t=TOKEN` | Password reset page |

## 🛡️ Middleware Options

### WebAuthOrRedirectMiddleware

For web pages - redirects to login if not authenticated:

```go
mux.Handle("/dashboard", auth.WebAuthOrRedirectMiddleware(dashboardHandler))
```

### ApiAuthOrErrorMiddleware

For API endpoints - returns JSON error if not authenticated:

```go
mux.Handle("/api/profile", auth.ApiAuthOrErrorMiddleware(profileHandler))
```

### WebAppendUserIdIfExistsMiddleware

Optional authentication - adds userID to context if authenticated, but doesn't redirect/error:

```go
mux.Handle("/products", auth.WebAppendUserIdIfExistsMiddleware(productsHandler))

func productsHandler(w http.ResponseWriter, r *http.Request) {
    userID := auth.GetCurrentUserID(r)
    if userID != "" {
        // Show personalized products
    } else {
        // Show public products
    }
}
```

## 🎨 Customization

### Custom Email Templates

```go
func customLoginEmailTemplate(ctx context.Context, email string, code string, options types.UserAuthOptions) string {
    return fmt.Sprintf(`
        <h1>Your Login Code</h1>
        <p>Hi %s,</p>
        <p>Your verification code is: <strong>%s</strong></p>
        <p>This code will expire in 1 hour.</p>
    `, email, code)
}

// Use in config
FuncEmailTemplateLoginCode: customLoginEmailTemplate,
```

### Custom Page Layout

```go
// The signature matches blogadmin/shopadmin — the function renders the
// ENTIRE document, so auth pages can be embedded inside your site shell
// (nav, footer, your own <head>). options carries the assets the page
// needs (Bootstrap, jQuery, page scripts) — inject them or the built-in
// forms will break. Return "" to fall back to the default page.
func customPageLayout(w http.ResponseWriter, r *http.Request, title string, body string, options types.LayoutOptions) string {
    var styles strings.Builder
    for _, s := range options.Styles {
        styles.WriteString("<style>" + s + "</style>")
    }
    for _, u := range options.StyleURLs {
        styles.WriteString(`<link rel="stylesheet" href="` + u + `">`)
    }
    var scripts strings.Builder
    for _, u := range options.ScriptURLs {
        scripts.WriteString(`<script src="` + u + `"></script>`)
    }
    for _, s := range options.Scripts {
        scripts.WriteString(s)
    }
    return fmt.Sprintf(`<!DOCTYPE html>
        <html>
        <head>
            <title>%s - My App</title>
            <link rel="stylesheet" href="/css/custom.css">
            %s
        </head>
        <body>
            <nav>My App</nav>
            <div class="container">%s</div>
            %s
        </body>
        </html>`, title, styles.String(), body, scripts.String())
}

// Use in config
FuncLayout: customPageLayout,
```

### Page Copy & Legal Links

Every built-in page's copy can be overridden field-by-field — empty
fields fall back to the package defaults, so you only set what you want
to change:

```go
PageOptions: types.PageOptions{
    Login: types.LoginPageOptions{
        Title:       "Welcome back",
        SubmitLabel: "Let me in",
    },
    MagicLink: types.MagicLinkPageOptions{
        SubmitLabel: "Email me a sign-in link",
    },
},
```

Or push customization after construction via setters:

```go
auth.SetLoginPageOptions(types.LoginPageOptions{Title: "Welcome back"})
auth.SetPageOptions(pageOptions) // whole aggregate in one call
```

Terms/Privacy links render as "By continuing, you agree to {Terms} and
{Privacy Policy}." inside the form card on login/register-type pages:

```go
LegalLinks: types.LegalLinks{
    Terms:   types.LegalLink{URL: "/terms", Target: types.LinkTargetNewTab},
    Privacy: types.LegalLink{URL: "/privacy"},
},
```

`LinkTargetModal` opens the link in an iframe overlay instead of
navigating — the target page must permit framing (its `X-Frame-Options`
header / CSP `frame-ancestors` can block the iframe).

### Cookie Configuration

When using cookies, the library defaults to secure settings:

- `HttpOnly: types.CookieHttpOnly` (true)
- `Secure: types.CookieSecure` (true)
- `SameSite: Lax`
- `Path: "/"`
- `MaxAge: 7200` (2 hours)

These defaults work for production deployments behind HTTPS or a reverse proxy that terminates TLS. For local development over plain HTTP, you can override `Secure` without losing the other defaults:

```go
// Production (or any HTTPS/reverse-proxy deployment)
auth.AuthCookieSet(w, r, token)
auth.AuthCookieRemove(w, r)

// Local development over HTTP
auth.AuthCookieSet(w, r, token, types.WithSecure(false))
auth.AuthCookieRemove(w, r, types.WithSecure(false))
```

You can also override any other cookie attribute with individual options:

```go
auth.AuthCookieSet(w, r, token,
    types.WithSecure(false),
    types.WithHttpOnly(true),
    types.WithSameSite(http.SameSiteLaxMode),
    types.WithMaxAge(3600),
    types.WithPath("/"),
    types.WithDomain("example.com"),
)
```

If you already have a complete `CookieConfig`, use `WithCookieConfig` to replace the defaults entirely:

```go
cfg := types.CookieConfig{
    HttpOnly: types.CookieHttpOnly,
    Secure:   types.CookieInsecure, // for local dev; use types.CookieSecure in production
    SameSite: http.SameSiteLaxMode,
    MaxAge:   2 * 60 * 60,
    Path:     "/",
}

auth.AuthCookieSet(w, r, token, types.WithCookieConfig(cfg))
auth.AuthCookieRemove(w, r, types.WithCookieConfig(cfg))
```

The same `CookieConfig` can also be configured once when creating the auth instance. Unset string fields (`""`) fall back to secure defaults, so you only need to set what you want to override:

```go
authInstance, err := auth.NewOtpAuth(types.ConfigOtp{
    Endpoint:     "/auth",
    UseCookies:   true,
    CookieConfig: &types.CookieConfig{
        HttpOnly: types.CookieHttpOnly,
        Secure:   types.CookieInsecure, // for local dev; use types.CookieSecure in production
        SameSite: http.SameSiteLaxMode,
        MaxAge:   2 * 60 * 60,
        Path:     "/",
    },
    // ... required callbacks
})
```

## 🔐 Token Storage Options

### Cookies (Recommended for web apps)

```go
UseCookies: true,
UseLocalStorage: false,
```

- Automatically set and sent with requests
- HttpOnly for security
- Works with server-side rendering

### LocalStorage (For SPAs)

```go
UseCookies: false,
UseLocalStorage: true,
```

- Client manages token storage
- Must send token in Authorization header
- Better for single-page applications

## 🚦 Rate Limiting

All authentication endpoints (login, registration, password restore/reset, verification) are protected by rate limiting.

**Defaults (in-memory limiter):**

- 5 attempts per IP and endpoint within a 15-minute sliding window
- Further attempts are blocked for 15 minutes (HTTP 429 with `Retry-After` header)

These options are shared by both `ConfigOtp` and `ConfigUsernameAndPassword`:

```go
// Rate limiting options (shared by both configs)
DisableRateLimit   bool                                                                                 // Set to true to disable rate limiting (not recommended for production)
FuncCheckRateLimit func(ip string, endpoint string) (allowed bool, retryAfter time.Duration, err error) // Optional: override default rate limiter
MaxLoginAttempts   int                                                                                  // Maximum attempts before lockout (default: 5)
LockoutDuration    time.Duration                                                                        // Duration for sliding window and lockout (default: 15 minutes)
```

**Example (username/password):**

```go
authInstance, err := auth.NewUsernameAndPasswordAuth(types.ConfigUsernameAndPassword{
    Endpoint:         "/auth",
    UrlRedirectOnSuccess: "/dashboard",

    MaxLoginAttempts: 5,
    LockoutDuration:  15 * time.Minute,

    // Optional: use your own distributed rate limiter (e.g., Redis-based)
    // FuncCheckRateLimit: func(ip, endpoint string) (bool, time.Duration, error) {
    //     // ... implement custom logic
    // },
})
```

## 📖 UserAuthOptions

All callback functions are context-aware and receive both a `ctx context.Context` and a `types.UserAuthOptions` value with request metadata:

```go
type UserAuthOptions struct {
    UserIp    string  // Client IP address
    UserAgent string  // Client user agent
}
```

Use this together with `ctx` for audit logging, security checks, or analytics:

```go
func userLogin(ctx context.Context, username string, password string, options types.UserAuthOptions) (userID string, err error) {
    // Log login attempt with structured logging (see Structured Logging section)
    slog.Info("login attempt",
        "ip", options.UserIp,
        "user_agent", options.UserAgent,
    )

    // Your login logic...
}
```

## 📊 Structured Logging

The library uses Go's `log/slog` package for structured logging in core flows.

- Both configuration structs accept an optional logger:

  ```go
  type ConfigOtp struct {
      // ... other fields ...
      Logger *slog.Logger // Optional: structured logger
  }

  type ConfigUsernameAndPassword struct {
      // ... other fields ...
      Logger *slog.Logger // Optional: structured logger
  }
  ```

- If `Logger` is `nil`, the constructors fall back to `slog.Default()`.
- The internal `Auth` instance keeps this logger and uses it to log:
  - Email send failures
  - Token generation/store errors
  - Password restore failures
  - Other internal errors along with `email`, `user_id`, `ip`, and `user_agent` where available

### Example: JSON structured logging

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))

authInstance, err := auth.NewUsernameAndPasswordAuth(types.ConfigUsernameAndPassword{
    Endpoint:             "/auth",
    UrlRedirectOnSuccess: "/dashboard",
    UseCookies:           true,

    Logger: logger, // Pass your structured logger here

    // ... required callbacks ...
})
if err != nil {
    log.Fatal(err)
}
```

## 🔍 Helper Methods

```go
// Get current authenticated user ID from request context
userID := auth.GetCurrentUserID(r)

// URL helpers
loginURL := auth.LinkLogin()
registerURL := auth.LinkRegister()
logoutURL := auth.LinkLogout()
passwordRestoreURL := auth.LinkPasswordRestore()
passwordResetURL := auth.LinkPasswordReset(token)

// API URL helpers
apiLoginURL := auth.LinkApiLogin()
apiRegisterURL := auth.LinkApiRegister()
apiLogoutURL := auth.LinkApiLogout()

// Enable/disable registration dynamically
auth.RegistrationEnable()
auth.RegistrationDisable()

// Impersonation helpers
if auth.IsImpersonationEnabled() {
    // Check if current request is an impersonation session
    isImpersonating := auth.IsImpersonating(r)
    realAdminID := auth.GetImpersonatorUserID(r)
    _ = isImpersonating
    _ = realAdminID
}

// AuthKnight helpers (only available with NewAuthKnightAuth)
// loginURL := auth.LinkAuthKnightRedirect(r)    // full login URL from request
// loginURL := auth.LinkAuthKnightLogin(back, next) // manual back_url + next_url
// callbackPath := auth.LinkAuthKnightCallback()   // callback path relative to endpoint
```

## ❓ Frequently Asked Questions

**Q: Can I use email instead of username?**  
A: Yes! The "username" parameter accepts email addresses. Most modern apps use email for authentication.

**Q: Can I run multiple auth instances?**  
A: Yes! You can have separate instances for different user types:

```go
// Regular users with passwordless
userAuth, _ := auth.NewOtpAuth(...)
mux.HandleFunc("/auth/", userAuth.Router().ServeHTTP)

// Admins with username/password
adminAuth, _ := auth.NewUsernameAndPasswordAuth(...)
mux.HandleFunc("/admin/auth/", adminAuth.Router().ServeHTTP)
```

**Q: How do I customize the UI?**  
A: Three levels: `ThemeCSS`/`CustomCSS` re-skin the built-in pages (e.g. a Bootlegance theme); `FuncLayout` renders the entire document so you can embed auth pages inside your site shell; or pass a fully custom page per method (`NewPasswordMethod(auth, myPage)`).

**Q: What databases are supported?**  
A: Any! You implement the storage callbacks, so it works with PostgreSQL, MySQL, MongoDB, Redis, or even in-memory stores.

**Q: Is this production-ready?**  
A: **Yes!** The library has:
- 90.2% test coverage with comprehensive test suite
- Structured error handling with error codes (no internal details leaked)
- CSRF protection and rate limiting
- Session invalidation on password reset
- Secure cookie defaults and input validation
- Structured logging for audit trails


**Q: How do I handle password reset?**  
A: The library includes built-in password reset flow. Users enter their email, receive a reset link, and set a new password.

**Q: Can I use this with an existing user system?**  
A: Absolutely! Just implement the callback functions to integrate with your existing database schema.

## 🧪 Testing

The library includes comprehensive tests. Run them with:

```sh
go test -v ./...
```

For coverage:

```sh
go test -cover ./...
```

## 📝 Working Examples

The [examples](./examples) directory contains complete working applications. Each example includes unit tests (`main_test.go`) and screenshots (`screenshot.png`, `screenshot_login.png`, `screenshot_code_verify.png`, etc.) for every step/screen of the authentication flow:

### [AuthKnight Example](./examples/authknight)
- Otp authentication via AuthKnight hosted login
- New user registration with verified email
- Screenshots: `screenshot_home.png`
- Run with: `cd examples/authknight && go run main.go`
- Available at: `http://localhost:8084`

### [Multi-Method Example](./examples/multimethod)
- Muxes username/password, email OTP, and magic-link login on a single router
- Screenshots: `screenshot_login_password.png`, `screenshot_login_otp.png`, `screenshot_login_magiclink.png`
- Run with: `cd examples/multimethod && go run main.go`
- Available at: `http://localhost:8084`

### [Otp Example](./examples/passwordless)
- Email-based authentication with verification codes
- Screenshots: `screenshot_login.png`, `screenshot_code_verify.png`, `screenshot_register.png`, `screenshot_register_code_verify.png`
- Run with: `cd examples/passwordless && go run main.go`
- Available at: `http://localhost:8083`

### [Username/Password Example](./examples/usernamepassword)
- Traditional username/password authentication & reset flow
- Screenshots: `screenshot_login.png`, `screenshot_register.png`, `screenshot_password_restore.png`, `screenshot_password_reset.png`
- Run with: `cd examples/usernamepassword && go run main.go`
- Available at: `http://localhost:8082`

### [Magic Link Example](./examples/magiclink)
- Standalone single-use emailed sign-in links
- Screenshots: `screenshot_login.png`
- Run with: `cd examples/magiclink && go run main.go`
- Available at: `http://localhost:8085`

### [Impersonation Example](./examples/impersonation)
- Administrator "login as" feature with session swapping
- Screenshots: `screenshot_login.png`
- Run with: `cd examples/impersonation && go run main.go`
- Available at: `http://localhost:8086`

### [Custom UI Example](./examples/customui)
- Custom page layout (`FuncLayout`), branding, and custom CSS
- Screenshots: `screenshot_login.png`
- Run with: `cd examples/customui && go run main.go`
- Available at: `http://localhost:8087`

All examples demonstrate:
- Complete callback implementations
- Unit tests (`main_test.go`) in each folder
- Full multi-screen UI screenshots (`screenshot_*.png`)
- Session management & protected routes

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

WIKI: https://dracory.github.io/auth/

## 📄 License

See [LICENSE](LICENSE) file for details.

## 🔗 Related Projects

- [authorizerdev/authorizer](https://github.com/authorizerdev/authorizer) - Open source authentication and authorization
- [markbates/goth](https://github.com/markbates/goth) - Multi-provider authentication
- [teamhanko/hanko](https://github.com/teamhanko/hanko) - Otp authentication
- [go-pkgz/auth](https://github.com/go-pkgz/auth) - Authentication service

---

Made with ❤️ by the Dracory team
