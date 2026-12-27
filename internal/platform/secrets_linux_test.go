//go:build !android

package platform

import (
	"bytes"
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestSecretsRoundTrip(t *testing.T) {
	keyring.MockInit()
	token := []byte("session-token")
	sealed, err := Secrets{}.Seal(token)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, token) {
		t.Fatal("the token is readable in the sealed data")
	}
	if got, err := (Secrets{}).Open(sealed); err != nil || !bytes.Equal(got, token) {
		t.Fatalf("Open = %q, %v", got, err)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := (Secrets{}).Open(sealed); err == nil {
		t.Fatal("changed data was accepted")
	}
	if _, err := (Secrets{}).Open(sealedPrefix); err == nil {
		t.Fatal("cut-off data was accepted")
	}
}

func TestSecretsOpensPlainToken(t *testing.T) {
	keyring.MockInit()
	for _, plain := range [][]byte{nil, []byte("token of an older version")} {
		if got, err := (Secrets{}).Open(plain); err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("Open(%q) = %q, %v", plain, got, err)
		}
	}
}

func TestSecretsWithoutKeyring(t *testing.T) {
	keyring.MockInit()
	sealed, _ := Secrets{}.Seal([]byte("token"))
	keyring.MockInitWithError(errors.New("no keyring"))
	defer keyring.MockInit()
	if got, err := (Secrets{}).Seal([]byte("token")); err != nil || string(got) != "token" {
		t.Fatalf("Seal = %q, %v", got, err)
	}
	if _, err := (Secrets{}).Open(sealed); err == nil {
		t.Fatal("sealed data opened without its key")
	}
}
