package tenant

import (
	"testing"
	"uuid"
)

func TestFrom(t *testing.T) {
	id := uuid.NewV7()
	if got, ok := From(With(t.Context(), id)); !ok || got != id {
		t.Fatalf("got %v, %v, want the tenant we put in", got, ok)
	}
	if _, ok := From(t.Context()); ok {
		t.Fatal("a context nobody touched has a tenant")
	}
	if _, ok := From(With(t.Context(), uuid.Nil())); ok {
		t.Fatal("the nil UUID counts as a tenant")
	}
}
