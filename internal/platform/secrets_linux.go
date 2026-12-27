//go:build !android

package platform

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "Vigil"
	keyringUser    = "local-data-key"
)

// sealedPrefix marks encrypted data. Anything else was stored as it is, by an
// older version or on a desktop without a keyring.
var sealedPrefix = []byte("vigil-sealed-1:")

// Secrets encrypts with a key kept in the desktop's keyring (the Secret
// Service, such as GNOME Keyring or KWallet). Without one it relies on the
// database file's permissions.
type Secrets struct{}

func (Secrets) Seal(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	aead, err := keyringCipher(true)
	if err != nil {
		log.Printf("no keyring, so the sign-in is stored unencrypted: %v", err)
		return data, nil
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(append(bytes.Clone(sealedPrefix), nonce...), nonce, data, nil), nil
}

func (Secrets) Open(data []byte) ([]byte, error) {
	sealed, ok := bytes.CutPrefix(data, sealedPrefix)
	if !ok {
		return data, nil
	}
	aead, err := keyringCipher(false)
	if err != nil {
		return nil, fmt.Errorf("the desktop keyring: %w", err)
	}
	if len(sealed) < aead.NonceSize() {
		return nil, errors.New("the stored data is cut short")
	}
	return aead.Open(nil, sealed[:aead.NonceSize()], sealed[aead.NonceSize():], nil)
}

// keyringCipher loads the key, first making one if there is none and create is
// set.
func keyringCipher(create bool) (cipher.AEAD, error) {
	var key []byte
	saved, err := keyring.Get(keyringService, keyringUser)
	switch {
	case err == nil:
		if key, err = base64.StdEncoding.DecodeString(saved); err != nil {
			return nil, err
		}
	case create && errors.Is(err, keyring.ErrNotFound):
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		if err := keyring.Set(keyringService, keyringUser, base64.StdEncoding.EncodeToString(key)); err != nil {
			return nil, err
		}
	default:
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
