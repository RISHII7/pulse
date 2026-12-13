package identity

import (
	"log/slog"
	"testing"

	"github.com/RISHII7/pulse/internal/platform/authn"
	"github.com/RISHII7/pulse/internal/platform/rpc"
	"github.com/RISHII7/pulse/internal/platform/rpc/rpctest"
	"github.com/RISHII7/pulse/internal/platform/server"
)

// Every call identity offers must refuse a caller with no token. The stores are nil
// on purpose: a call that gets as far as a store has already gone too far.
func TestEveryCallNeedsAToken(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	srv := server.New(log)
	Mount(srv, nil, nil, nil, rpc.HandlerOptions(log, authn.NewVerifier(authn.Keys{})))
	rpctest.RequireToken(t, srv, "pulse.identity.v1")
}
