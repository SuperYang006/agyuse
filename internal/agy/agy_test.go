package agy

import (
	"encoding/base64"
	"testing"
)

func TestEmail(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"email":"a@x.com"}`))
	cases := map[string]Credential{
		"id_token_email": Credential(`{"token":{},"id_token_email":"a@x.com"}`),
		"id_token":       Credential(`{"token":{},"id_token":"h.` + payload + `.s"}`),
	}
	for name, c := range cases {
		if got, err := Email(c); err != nil || got != "a@x.com" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
	if _, err := Email(Credential(`{"token":{}}`)); err == nil {
		t.Error("expected an error for a credential without an email")
	}
}
