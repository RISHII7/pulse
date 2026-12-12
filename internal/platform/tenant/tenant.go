// Package tenant carries the tenant a request works for, in the context,
// and all the way into the database transaction.
package tenant

import (
	"context"
	"errors"
	"uuid"
)

// ErrNoTenant means somebody asked for tenant data without saying whose.
var ErrNoTenant = errors.New("tenant: no tenant in the context")

type key struct{}

// With returns a context that works for the tenant with this ID.
func With(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, key{}, id)
}

// From returns the tenant that ctx works for, and false when it has none.
func From(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(key{}).(uuid.UUID)
	return id, ok && id != uuid.Nil()
}
