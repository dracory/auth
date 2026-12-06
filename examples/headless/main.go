// Headless example: compose a Bearer-token login endpoint from the exported
// verifier interface, post-auth pipeline, and rate-limit middleware.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/dracory/api"
	"github.com/dracory/auth"
	"github.com/dracory/auth/middlewares"
	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
	"github.com/dracory/req"
)

// demoVerifier stands in for authknight.Verifier in this runnable example.
// Real AuthKnight applications normally use authknight.NewVerifier().
type demoVerifier struct{}

func (demoVerifier) VerifyToken(_ context.Context, token string) (types.VerifiedIdentity, error) {
	if token != "valid-once-token" {
		return types.VerifiedIdentity{}, errors.New("invalid once token")
	}
	return types.VerifiedIdentity{Email: "user@example.com"}, nil
}

type demoStore struct {
	mu       sync.Mutex
	users    map[string]string
	sessions map[string]string
}

func newDemoStore() *demoStore {
	return &demoStore{users: map[string]string{}, sessions: map[string]string{}}
}

func (s *demoStore) findOrCreate(_ context.Context, email string, _ types.UserAuthOptions) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if userID, ok := s.users[email]; ok {
		return userID, nil
	}
	userID := "user-" + hex.EncodeToString([]byte(email))
	s.users[email] = userID
	return userID, nil
}

func (s *demoStore) createSession(_ context.Context, userID string, _ types.UserAuthOptions) (types.SessionInterface, error) {
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return nil, err
	}
	key := hex.EncodeToString(keyBytes)

	session := utils.NewMemSession()
	session.SetUserID(userID)
	session.SetKey(key)
	session.SetExpiresAt(time.Now().Add(2 * time.Hour))

	s.mu.Lock()
	s.sessions[key] = userID
	s.mu.Unlock()
	return session, nil
}

func main() {
	store := newDemoStore()
	verifier := demoVerifier{}
	hooks := types.PostAuthHooks{
		UserFindByEmailOrCreate: store.findOrCreate,
		UserIsActive:            func(context.Context, string, types.UserAuthOptions) bool { return true },
		SessionCreate:           store.createSession,
		RegistrationComplete: func(context.Context, string) (bool, error) {
			// The demo never collects names, so clients can see the machine-
			// readable incomplete-registration state in the login response.
			return false, nil
		},
	}

	mux := http.NewServeMux()
	login := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		identity, err := verifier.VerifyToken(r.Context(), r.FormValue("once"))
		if err != nil {
			api.Respond(w, r, api.Error(types.MsgInvalidCredentials))
			return
		}

		result, err := auth.PostAuth(r.Context(), identity.Email, types.UserAuthOptions{
			UserIp:    req.GetIP(r),
			UserAgent: r.UserAgent(),
		}, hooks)
		if err != nil {
			api.Respond(w, r, api.Error(err.Error()))
			return
		}

		api.Respond(w, r, api.SuccessWithData(types.MsgLoginSuccess, map[string]any{
			"token":              result.Token,
			"email":              identity.Email,
			"needs_registration": result.NeedsRegistration,
		}))
	})

	limiter := utils.NewInMemoryRateLimiter(5, 15*time.Minute, 15*time.Minute)
	defer limiter.Stop()
	mux.Handle("POST /api/auth/login", middlewares.RateLimitMiddleware(login, limiter, "/api/auth/login"))

	log.Println("headless auth example listening on http://127.0.0.1:8095")
	log.Fatal(http.ListenAndServe("127.0.0.1:8095", mux))
}
