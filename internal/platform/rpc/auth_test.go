package rpc

import (
	"context"
	"testing"
	"uuid"

	"github.com/RISHII7/pulse/internal/platform/authn"
)

// These tests sign the way the gateway does, and their handlers check the way a service does.
var (
	signer = authn.NewSigner(authn.NewKey())
	tokens = authn.NewVerifier(signer.Keys())
)

// signed returns a context that carries a fresh token for no tenant.
func signed(t *testing.T) context.Context {
	return signedBy(t, signer, uuid.Nil())
}

// signedBy returns a context that carries a token for a tenant, signed by s.
func signedBy(t *testing.T, s *authn.Signer, tenantID uuid.UUID) context.Context {
	t.Helper()
	token, err := s.Sign(authn.Claims{Tenant: tenantID, Subject: "ada"})
	if err != nil {
		t.Fatal(err)
	}
	return authn.WithToken(t.Context(), token)
}
