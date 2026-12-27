package notify

import (
	"crypto/ecdh"
	"encoding/base64"
	"testing"
)

func TestSealMatchesTheStandard(t *testing.T) {
	key := func(s string) []byte {
		t.Helper()
		b, err := decodeKey(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	sender, err := ecdh.P256().NewPrivateKey(key("yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := ecdh.P256().NewPublicKey(key("BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := seal([]byte("When I grow up, I want to be a watermelon"), receiver, sender, key("BTBZMqHH6r4Tts7J_aSIgg"), key("DGv6ra1nlYgDCS1FRnbzlw"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPTpK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if text := base64.RawURLEncoding.EncodeToString(got); text != want {
		t.Fatalf("got  %s\nwant %s", text, want)
	}
}

func TestOnlyKnownPushServicesAreCalled(t *testing.T) {
	for endpoint, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/x":       true,
		"http://fcm.googleapis.com/fcm/send/x":        false,
		"https://fcm.googleapis.com:8443/x":           false,
		"https://fcm.googleapis.com.example.com/x":    false,
		"https://127.0.0.1/x":                         false,
		"https://updates.push.services.mozilla.com/x": true,
	} {
		if got := ValidEndpoint(endpoint); got != want {
			t.Errorf("%s: %v", endpoint, got)
		}
	}
}
