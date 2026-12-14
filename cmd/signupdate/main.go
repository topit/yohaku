// Command signupdate runs only in the release job, after packaging.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"yohaku"
	"yohaku/internal/updatefeed"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "keygen" {
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			log.Fatal(err)
		}
		f, err := os.OpenFile("yohaku-update.key", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := f.WriteString(base64.StdEncoding.EncodeToString(key)); err != nil {
			log.Fatal(err)
		}
		if err := f.Close(); err != nil {
			log.Fatal(err)
		}
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("YOHAKU_UPDATE_PRIVATE_KEY"))
	if err != nil || len(key) != ed25519.PrivateKeySize || !ed25519.NewKeyFromSeed(key[:32]).Equal(ed25519.PrivateKey(key)) || base64.StdEncoding.EncodeToString(key[32:]) != os.Getenv("YOHAKU_UPDATE_PUBLIC_KEY") {
		log.Fatal("missing or mismatched update keys")
	}
	for _, target := range []string{"darwin-arm64", "darwin-amd64", "windows-arm64", "windows-amd64"} {
		base := updatefeed.Base(yohaku.Version, target)
		archive, err := os.ReadFile("dist/" + base + ".tar.gz")
		if err != nil {
			log.Fatal(err)
		}
		sum := sha256.Sum256(archive)
		m := updatefeed.Manifest{Version: yohaku.Version, Preview: yohaku.Preview, URL: base + ".tar.gz", Size: int64(len(archive)), Signature: ed25519.Sign(key, sum[:])}
		payload, err := json.Marshal(m)
		if err != nil {
			log.Fatal(err)
		}
		data, err := json.Marshal(updatefeed.Envelope{Payload: payload, Signature: ed25519.Sign(key, payload)})
		if err != nil {
			log.Fatal(err)
		}
		if _, err := updatefeed.Verify(data, key[32:], yohaku.Version, target, yohaku.Preview); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile("dist/"+base+".json", data, 0644); err != nil {
			log.Fatal(err)
		}
	}
}
