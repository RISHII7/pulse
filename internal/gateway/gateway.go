// Package gateway is Pulse's only public door: REST and JSON on the outside,
// ConnectRPC to the services on the inside.
package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	identityv1 "github.com/RISHII7/pulse/gen/pulse/identity/v1"
	"github.com/RISHII7/pulse/gen/pulse/identity/v1/identityv1connect"
)

// API holds the public routes, and the clients they call.
type API struct {
	log  *slog.Logger
	orgs identityv1connect.OrganizationServiceClient
}

// New returns the API. It reaches identity through orgs.
func New(log *slog.Logger, orgs identityv1connect.OrganizationServiceClient) *API {
	return &API{log: log, orgs: orgs}
}

// organization is the public JSON. It's ours to keep stable, whatever the contract inside does.
type organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}

func public(o *identityv1.Organization) organization {
	return organization{
		ID: o.GetId(), Name: o.GetName(), Slug: o.GetSlug(), CreatedAt: o.GetCreatedAt().AsTime(),
	}
}

// decode reads one JSON object of at most a megabyte, and refuses fields it doesn't know.
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid body: %w", err)
	}
	if dec.More() {
		return errors.New("invalid body: one JSON object, and nothing after it")
	}
	return nil
}

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
