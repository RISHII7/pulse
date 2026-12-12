package authn

import (
	"encoding/base64"
	"testing"
)

func TestParseKey(t *testing.T) {
	seed := base64.StdEncoding.EncodeToString(NewKey().Seed())
	key, err := ParseKey(seed)
	if err != nil {
		t.Fatal(err)
	}
	// The same seed is the same key, so a restart in prod keeps the key ID.
	again, _ := ParseKey(seed)
	if KeyID(public(key)) != KeyID(public(again)) {
		t.Fatal("one seed gave two key IDs")
	}
	short := base64.StdEncoding.EncodeToString([]byte("too short"))
	for _, bad := range []string{"", "not base64!", short} {
		if _, err := ParseKey(bad); err == nil {
			t.Fatalf("%q was accepted as a signing key", bad)
		}
	}
}
