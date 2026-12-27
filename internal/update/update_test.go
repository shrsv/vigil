package update

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/sha512"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetchKeepsOnlySignedFiles(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	public := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	sum := sha512.Sum512([]byte("the app"))
	signature, err := key.Sign(nil, sum[:], crypto.SHA512)
	if err != nil {
		t.Fatal(err)
	}
	body := "the app"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(body)) }))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "app.apk")

	if err := Fetch(context.Background(), server.URL, path, signature, public); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "the app" {
		t.Fatalf("saved %q", got)
	}
	body = "something else"
	if Fetch(context.Background(), server.URL, path, signature, public) == nil {
		t.Fatal("accepted a changed file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("kept a file with a wrong signature")
	}
	if Fetch(context.Background(), server.URL, path, nil, public) == nil {
		t.Fatal("accepted an unsigned file")
	}
}
