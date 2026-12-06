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
	// WhoEndpoint is AuthKnight's once-token verification endpoint.
	WhoEndpoint = "/api/who"
)

// Verifier verifies AuthKnight once tokens through AuthKnight's /api/who
// endpoint. It implements types.TokenVerifier.
type Verifier struct {
	baseURL    string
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
		baseURL: DefaultBaseURL,
		timeout: DefaultHTTPTimeout,
	}
	for _, option := range options {
		if option != nil {
			option(v)
		}
	}
	if v.baseURL == "" {
		v.baseURL = DefaultBaseURL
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
// identity. The token is sent form-encoded to {baseURL}/api/who, matching
// AuthKnight's wire protocol.
func (v *Verifier) VerifyToken(ctx context.Context, onceToken string) (types.VerifiedIdentity, error) {
	if strings.TrimSpace(onceToken) == "" {
		return types.VerifiedIdentity{}, fmt.Errorf("once token is required")
	}

	form := url.Values{}
	form.Set("once", onceToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.baseURL+WhoEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("failed to create authknight request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := v.httpClient.Do(req)
	if err != nil {
		return types.VerifiedIdentity{}, fmt.Errorf("authknight API call failed: %w", err)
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
