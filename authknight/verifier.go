// Package authknight provides the exported AuthKnight once-token verifier
// for headless/API authentication flows.
package authknight

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/dracory/auth/types"
)

const (
	// DefaultBaseURL is the production AuthKnight service base URL.
	DefaultBaseURL = "https://authknight.com"
	// DefaultHTTPTimeout is the default timeout for verification calls.
	DefaultHTTPTimeout = 10 * time.Second
	// WhoEndpoint is AuthKnight's canonical flow-neutral once-token verification endpoint.
	WhoEndpoint = "/api/v1/who"
	// EmbedWhoEndpoint is AuthKnight's embedded-flow compatibility endpoint.
	EmbedWhoEndpoint = "/api/v1/embed/who"
	// LegacyWhoEndpoint is AuthKnight's deprecated once-token verification endpoint.
	LegacyWhoEndpoint = "/api/who"
)

// Verifier verifies AuthKnight once tokens through AuthKnight's verification
// endpoint. It implements types.TokenVerifier.
type Verifier struct {
	baseURL    string
	endpoint   string
	timeout    time.Duration
	httpClient *http.Client
}

// Option configures a Verifier.
type Option func(*Verifier)

// WithBaseURL overrides the AuthKnight service base URL. It is primarily
// useful for tests and compatible self-hosted services.
func WithBaseURL(baseURL string) Option {
	return func(v *Verifier) { v.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithEndpoint overrides the verification endpoint path. It is primarily
// useful for tests, legacy AuthKnight-compatible services, or deployments
// that intentionally expose a different verification route.
func WithEndpoint(endpoint string) Option {
	return func(v *Verifier) { v.endpoint = endpoint }
}

// WithHTTPTimeout overrides the verification request timeout.
func WithHTTPTimeout(timeout time.Duration) Option {
	return func(v *Verifier) { v.timeout = timeout }
}

// WithHTTPClient supplies a custom HTTP client. When supplied, the client is
// used as-is; WithHTTPTimeout still applies to requests through the context.
func WithHTTPClient(client *http.Client) Option {
	return func(v *Verifier) { v.httpClient = client }
}

// NewVerifier creates an AuthKnight once-token verifier.
func NewVerifier(options ...Option) *Verifier {
	v := &Verifier{
		baseURL:  DefaultBaseURL,
		endpoint: WhoEndpoint,
		timeout:  DefaultHTTPTimeout,
	}
	for _, option := range options {
		if option != nil {
			option(v)
		}
	}
	if v.baseURL == "" {
		v.baseURL = DefaultBaseURL
	}
	if strings.TrimSpace(v.endpoint) == "" {
		v.endpoint = WhoEndpoint
	}
	if !strings.HasPrefix(v.endpoint, "/") {
		v.endpoint = "/" + v.endpoint
	}
	if v.timeout <= 0 {
		v.timeout = DefaultHTTPTimeout
	}
	if v.httpClient == nil {
		v.httpClient = &http.Client{Timeout: v.timeout}
	}
	return v
}

type whoResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Email   string `json:"email"`
		BackURL string `json:"back_url"`
	} `json:"data"`
}

// VerifyToken verifies an AuthKnight once token and returns the verified
// identity. The token is sent as a form-encoded POST body field to
// {baseURL}{endpoint}, keeping it out of URL query logs. Transport errors are
// still credential-redacted because custom endpoints may contain query data and
// Go's url.Error includes request URLs.
func (v *Verifier) VerifyToken(ctx context.Context, onceToken string) (types.VerifiedIdentity, error) {
	onceToken = strings.TrimSpace(onceToken)
	if onceToken == "" {
		return types.VerifiedIdentity{}, fmt.Errorf("once token is required")
	}

	verificationURL, err := url.Parse(v.baseURL + v.endpoint)
	if err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("failed to create authknight request URL: %w", err)
	}

	form := url.Values{}
	form.Set("once", onceToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verificationURL.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("failed to create authknight request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("authknight API call failed: %s", redactOnceFromError(err, onceToken))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return types.VerifiedIdentity{}, fmt.Errorf("authknight API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("failed to read authknight response body: %w", err)
	}

	var parsed whoResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("failed to parse authknight response: %w", err)
	}
	if parsed.Status != "success" {
		return types.VerifiedIdentity{}, fmt.Errorf("authknight verification failed: status=%s message=%s", parsed.Status, parsed.Message)
	}
	if parsed.Data.Email == "" {
		return types.VerifiedIdentity{}, fmt.Errorf("authknight verification returned an empty email")
	}

	attributes := map[string]string{}
	if parsed.Data.BackURL != "" {
		attributes["back_url"] = parsed.Data.BackURL
	}
	return types.VerifiedIdentity{Email: parsed.Data.Email, Attributes: attributes}, nil
}

// VerifyOnce verifies an AuthKnight once token with a temporary verifier.
// Applications that verify repeatedly should create one Verifier and reuse it.
func VerifyOnce(ctx context.Context, onceToken string, options ...Option) (types.VerifiedIdentity, error) {
	return NewVerifier(options...).VerifyToken(ctx, onceToken)
}

var _ types.TokenVerifier = (*Verifier)(nil)

// redactOnceFromError removes the once credential from transport error text.
// Go's url.Error includes the request URL, including query parameters. The
// token is normally alphanumeric, but both raw and escaped forms are redacted
// so the verifier remains safe for compatible providers with broader token
// alphabets.
func redactOnceFromError(err error, onceToken string) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	for _, secret := range []string{onceToken, url.QueryEscape(onceToken)} {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[redacted]")
		}
	}
	return message
}
