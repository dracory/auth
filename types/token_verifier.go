package types

import "context"

// VerifiedIdentity is the transport-neutral result of verifying an external
// provider token. Email is the verified identity used by the post-auth
// pipeline. Attributes carries provider-specific additive fields (for
// example AuthKnight's back_url) without widening this contract.
type VerifiedIdentity struct {
	Email      string
	Attributes map[string]string
}

// TokenVerifier verifies an opaque external provider token and returns the
// verified identity. Implementations must not create users or sessions; those
// belong to the post-auth pipeline.
type TokenVerifier interface {
	VerifyToken(ctx context.Context, token string) (VerifiedIdentity, error)
}
