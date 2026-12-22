package middlewares

import (
	"context"
	"net/http"

	"github.com/dracory/api"
	"github.com/dracory/auth/types"
	"github.com/dracory/auth/utils"
	"github.com/dracory/req"
)

// ApiAuthOrErrorMiddleware checks that an authentication token
// exists, and then finds the userID based on it. On success appends
// the user ID to the context. On failure it will return an
// unauthenticated JSON response with HTTP 401.
func ApiAuthOrErrorMiddleware(next http.Handler, a types.AuthSharedInterface) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authToken := utils.AuthTokenRetrieveWithName(r, a.GetUseCookies(), a.GetCookieName())

		if authToken == "" {
			writeUnauthenticatedResponse(w, r, "auth token is required")
			return
		}

		userID, err := a.GetFuncUserFindByAuthToken()(r.Context(), authToken, types.UserAuthOptions{
			UserIp:    req.GetIP(r),
			UserAgent: r.UserAgent(),
		})

		if err != nil {
			writeUnauthenticatedResponse(w, r, "auth token is required")
			return
		}

		if userID == "" {
			writeUnauthenticatedResponse(w, r, "user id is required")
			return
		}

		ctx := context.WithValue(r.Context(), types.AuthenticatedUserID{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// writeUnauthenticatedResponse writes the standard unauthenticated JSON
// envelope with HTTP 401. The Content-Type header is set before
// WriteHeader; Go freezes the response header map once WriteHeader is
// called, so ordering here is security-relevant rather than cosmetic.
func writeUnauthenticatedResponse(w http.ResponseWriter, r *http.Request, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	api.Respond(w, r, api.Unauthenticated(message))
}
