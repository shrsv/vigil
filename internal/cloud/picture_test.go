package cloud

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/shrsv/vigil/internal/domain"
)

// google answers for the picture host and passes everything else on.
type google struct{ body []byte }

func (g google) RoundTrip(r *http.Request) (*http.Response, error) {
	if !strings.HasSuffix(r.URL.Host, ".googleusercontent.com") {
		return http.DefaultTransport.RoundTrip(r)
	}
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(g.body)), Request: r}, nil
}

var png = []byte("\x89PNG\r\n\x1a\nrest")

func TestPicture(t *testing.T) {
	const good = "https://lh3.googleusercontent.com/a/x=s96-c"
	for _, test := range []struct {
		name, address string
		body          []byte
		want          bool
	}{
		{"image", good, png, true},
		{"none", "", png, false},
		{"other host", "https://example.com/x.png", png, false},
		{"lookalike host", "https://evilgoogleusercontent.com/x.png", png, false},
		{"not https", "http://lh3.googleusercontent.com/x", png, false},
		{"not an image", good, []byte("<html>no</html>"), false},
		{"too large", good, append(bytes.Clone(png), make([]byte, maxPicture)...), false},
	} {
		c := &Client{HTTP: &http.Client{Transport: google{test.body}}}
		got := c.picture(context.Background(), test.address)
		if strings.HasPrefix(got, "data:image/png;base64,") != test.want || (got != "") != test.want {
			t.Errorf("%s: got %.40q", test.name, got)
		}
	}
}

func TestPictureFollowsSignIn(t *testing.T) {
	fake := &server{email: "a@example.com", rows: map[int64]domain.Entry{}, picture: "https://lh3.googleusercontent.com/a/x"}
	ts := httptest.NewServer(fake)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := &Client{Store: open(t), Secrets: plain{}, HTTP: &http.Client{Transport: google{png}}}
	if err := c.SignIn(ctx, ts.URL, browser); err != nil {
		t.Fatal(err)
	}
	if s, _ := c.Status(); !strings.HasPrefix(s.Picture, "data:image/png") {
		t.Fatalf("after sign-in: %q", s.Picture)
	}
	if err := c.SignOut(ctx); err != nil {
		t.Fatal(err)
	}
	if s, _ := c.Status(); s.Picture != "" {
		t.Fatal("the picture stayed after signing out")
	}
}
