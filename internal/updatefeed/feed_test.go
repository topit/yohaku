package updatefeed

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
)

func TestSignedReleaseBinding(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	m := Manifest{Version: "1.2.3", Preview: true, URL: "Yohaku-v1.2.3-darwin-arm64-update.tar.gz", Size: 125, Signature: make([]byte, 64)}
	payload, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	e := Envelope{Payload: payload, Signature: ed25519.Sign(key, payload)}
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		version, target string
		preview, valid  bool
	}{
		{"1.2.3", "darwin-arm64", true, true},
		{"1.2.4", "darwin-arm64", true, false},
		{"1.2.3", "darwin-amd64", true, false},
		{"1.2.3", "windows-arm64", true, false},
		{"1.2.3", "darwin-arm64", false, false},
	} {
		if _, err := Verify(data, pub, tc.version, tc.target, tc.preview); (err == nil) != tc.valid {
			t.Errorf("%+v: %v", tc, err)
		}
	}
	m.Size++
	e.Payload, _ = json.Marshal(m)
	data, _ = json.Marshal(e)
	if _, err := Verify(data, pub, "1.2.3", "darwin-arm64", true); err == nil {
		t.Fatal("accepted modified manifest")
	}
}
