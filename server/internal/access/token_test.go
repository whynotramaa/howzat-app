package access

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type issuer struct {
	t       *testing.T
	kid     string
	key     ed25519.PrivateKey
	fetches int
}

func (i *issuer) rotate(kid string) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		i.t.Fatal(err)
	}
	i.kid, i.key = kid, key
}

func (i *issuer) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	i.fetches++
	x := base64.RawURLEncoding.EncodeToString(i.key.Public().(ed25519.PublicKey))
	_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kid": i.kid, "kty": "OKP", "crv": "Ed25519", "x": x}}})
}

func (i *issuer) token(alg string, claims map[string]any) string {
	part := func(v any) string {
		b, err := json.Marshal(v)
		if err != nil {
			i.t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(b)
	}
	signed := part(map[string]string{"alg": alg, "kid": i.kid}) + "." + part(claims)
	return signed + "." + base64.RawURLEncoding.EncodeToString(ed25519.Sign(i.key, []byte(signed)))
}

func TestTokens(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	const home = "https://howzat.test"
	from := &issuer{t: t}
	from.rotate("one")
	server := httptest.NewServer(from)
	t.Cleanup(server.Close)
	keys := NewJWKS(server.URL, home, func() time.Time { return now })
	claims := func(change map[string]any) map[string]any {
		c := map[string]any{"sub": "user-1", "iss": home, "aud": home, "exp": now.Add(15 * time.Minute).Unix()}
		for k, v := range change {
			c[k] = v
		}
		return c
	}
	good := from.token("EdDSA", claims(nil))
	if id, err := keys.Verify(t.Context(), good); err != nil || id != "user-1" {
		t.Fatalf("got %q, %v", id, err)
	}
	for name, token := range map[string]string{
		"not a token":       "hello",
		"no signature":      good[:len(good)-86],
		"changed claims":    good[:40] + "A" + good[41:],
		"another algorithm": from.token("none", claims(nil)),
		"another issuer":    from.token("EdDSA", claims(map[string]any{"iss": "https://evil.test"})),
		"another audience":  from.token("EdDSA", claims(map[string]any{"aud": "https://evil.test"})),
		"expired":           from.token("EdDSA", claims(map[string]any{"exp": now.Add(-time.Minute).Unix()})),
		"nobody":            from.token("EdDSA", claims(map[string]any{"sub": ""})),
	} {
		if id, err := keys.Verify(t.Context(), token); err == nil {
			t.Errorf("%s was accepted as %q", name, id)
		}
	}

	from.rotate("two")
	fresh := from.token("EdDSA", claims(nil))
	if _, err := keys.Verify(t.Context(), fresh); err == nil {
		t.Error("asked for keys again too soon")
	}
	now = now.Add(refetchAfter)
	if _, err := keys.Verify(t.Context(), fresh); err != nil {
		t.Error("a new key was refused:", err)
	}
	if _, err := keys.Verify(t.Context(), good); err == nil {
		t.Error("a retired key still works")
	}
	if from.fetches != 2 {
		t.Errorf("fetched keys %d times", from.fetches)
	}
}
