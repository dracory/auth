package authknight_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dracory/auth/authknight"
)

func TestVerifierVerifyTokenSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/who" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method %q", r.Method)
		}
		if got := r.URL.Query().Get("once"); got != "" {
			t.Fatalf("once must not be sent in query, got %q", got)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if got := r.PostForm.Get("once"); got != "once-token" {
			t.Fatalf("unexpected once form value %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","message":"ok","data":{"email":"u@example.com","back_url":"/dash"}}`))
	}))
	defer server.Close()

	identity, err := authknight.NewVerifier(
		authknight.WithBaseURL(server.URL),
		authknight.WithHTTPTimeout(time.Second),
	).VerifyToken(context.Background(), "once-token")
	if err != nil {
		t.Fatal(err)
	}
	if identity.Email != "u@example.com" {
		t.Fatalf("unexpected email %q", identity.Email)
	}
	if identity.Attributes["back_url"] != "/dash" {
		t.Fatalf("unexpected attributes %#v", identity.Attributes)
	}
}

func TestVerifierVerifyTokenRejectsEmptyToken(t *testing.T) {
	_, err := authknight.NewVerifier().VerifyToken(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "once token is required") {
		t.Fatalf("expected empty token error, got %v", err)
	}
}

func TestVerifierVerifyTokenRejectsNonSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"error","message":"bad once","data":{}}`))
	}))
	defer server.Close()

	_, err := authknight.NewVerifier(authknight.WithBaseURL(server.URL)).VerifyToken(context.Background(), "bad")
	if err == nil || !strings.Contains(err.Error(), "bad once") {
		t.Fatalf("expected verification error, got %v", err)
	}
}

func TestVerifierVerifyTokenRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	_, err := authknight.NewVerifier(authknight.WithBaseURL(server.URL)).VerifyToken(context.Background(), "bad")
	if err == nil || !strings.Contains(err.Error(), "status 502") {
		t.Fatalf("expected HTTP status error, got %v", err)
	}
}

func TestVerifierVerifyTokenEndpointOverride(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/who" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","message":"ok","data":{"email":"legacy@example.com"}}`))
	}))
	defer server.Close()

	identity, err := authknight.NewVerifier(
		authknight.WithBaseURL(server.URL),
		authknight.WithEndpoint(authknight.LegacyWhoEndpoint),
	).VerifyToken(context.Background(), "once-token")
	if err != nil {
		t.Fatal(err)
	}
	if identity.Email != "legacy@example.com" {
		t.Fatalf("unexpected email %q", identity.Email)
	}
}

func TestVerifierVerifyTokenRedactsOnceFromTransportErrors(t *testing.T) {
	once := "SECRETONCE123"
	_, err := authknight.NewVerifier(
		authknight.WithBaseURL("http://127.0.0.1:1"),
		authknight.WithHTTPTimeout(100*time.Millisecond),
	).VerifyToken(context.Background(), once)
	if err == nil {
		t.Fatal("expected transport error")
	}
	if strings.Contains(err.Error(), once) {
		t.Fatalf("transport error leaks once credential: %v", err)
	}
}

func TestVerifierVerifyTokenRedactsOnceFromCustomEndpointURLs(t *testing.T) {
	once := "SECRETONCE123"
	_, err := authknight.NewVerifier(
		authknight.WithBaseURL("http://127.0.0.1:1"),
		authknight.WithEndpoint("/api/v1/who?once="+once),
		authknight.WithHTTPTimeout(100*time.Millisecond),
	).VerifyToken(context.Background(), once)
	if err == nil {
		t.Fatal("expected transport error")
	}
	if strings.Contains(err.Error(), once) {
		t.Fatalf("transport error leaks once credential: %v", err)
	}
	if !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("transport error is not redacted: %v", err)
	}
}

func TestVerifyOnceUsesWireProtocol(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","message":"ok","data":{"email":"once@example.com"}}`))
	}))
	defer server.Close()

	identity, err := authknight.VerifyOnce(context.Background(), "abc", authknight.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if identity.Email != "once@example.com" {
		t.Fatalf("unexpected email %q", identity.Email)
	}
}
