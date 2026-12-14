// Package updatefeed binds MyGo's archive signature to a Yohaku release.
package updatefeed

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
)

const MaxSize = 64 << 20

type Manifest struct {
	Version   string `json:"version"`
	Preview   bool   `json:"preview"`
	URL       string `json:"url"`
	Size      int64  `json:"size"`
	Signature []byte `json:"signature"`
}

type Envelope struct {
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"`
}

func Base(version, target string) string {
	return "Yohaku-v" + version + "-" + target + "-update"
}

func Verify(data []byte, key ed25519.PublicKey, version, target string, preview bool) (Manifest, error) {
	var e Envelope
	var m Manifest
	if len(key) != ed25519.PublicKeySize || json.Unmarshal(data, &e) != nil || !ed25519.Verify(key, e.Payload, e.Signature) ||
		json.Unmarshal(e.Payload, &m) != nil || m.Version != version || m.Preview != preview ||
		m.URL != Base(version, target)+".tar.gz" || m.Size <= 0 || m.Size > MaxSize || len(m.Signature) != ed25519.SignatureSize {
		return Manifest{}, errors.New("invalid signed Yohaku update")
	}
	return m, nil
}
