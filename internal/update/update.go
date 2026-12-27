// Package update downloads a release and checks its signature. The phone needs
// it because the desktop updater downloads next to the running program, which
// Android does not allow.
package update

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

// limit is far above any APK, and stops a wrong address from filling the phone.
const limit = 500 << 20

// Fetch downloads address into the file at path. The file is left there only
// if signature is an Ed25519ph signature of it by publicKey (PEM).
func Fetch(ctx context.Context, address, path string, signature, publicKey []byte) (err error) {
	block, _ := pem.Decode(publicKey)
	if block == nil {
		return errors.New("update: bad public key")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok {
		return errors.New("update: bad public key")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("update: download failed: %s", res.Status)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, f.Close())
		if err != nil {
			_ = os.Remove(path)
		}
	}()
	hash := sha512.New()
	if _, err := io.Copy(io.MultiWriter(f, hash), io.LimitReader(res.Body, limit)); err != nil {
		return err
	}
	if err := ed25519.VerifyWithOptions(pub, hash.Sum(nil), signature, &ed25519.Options{Hash: crypto.SHA512}); err != nil {
		return errors.New("update: the download's signature is wrong")
	}
	return nil
}
