package cloud

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"github.com/shrsv/vigil/internal/domain"
	"github.com/shrsv/vigil/internal/store"
)

type plain struct{}

func (plain) Seal(b []byte) ([]byte, error) { return b, nil }
func (plain) Open(b []byte) ([]byte, error) { return b, nil }

// server is a tiny stand-in for the Worker: newest edit per slot wins.
type server struct {
	email    string
	rows     map[int64]domain.Entry
	signedIn bool
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/health":
		json.NewEncoder(w).Encode(map[string]any{"signIn": []string{"google"}})
	case "/auth/token":
		s.signedIn = true
		json.NewEncoder(w).Encode(map[string]string{"token": "t", "email": s.email})
	case "/v1/sync":
		if !s.signedIn || r.Header.Get("Authorization") != "Bearer t" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body struct{ Changes []domain.Entry }
		json.NewDecoder(r.Body).Decode(&body)
		for _, e := range body.Changes {
			if old, ok := s.rows[e.SlotStart]; !ok || e.UpdatedAt > old.UpdatedAt {
				s.rows[e.SlotStart] = e
			}
		}
		out := []domain.Entry{}
		for _, e := range s.rows {
			out = append(out, e)
		}
		json.NewEncoder(w).Encode(map[string]any{"cursor": "1:1", "changes": out})
	}
}

func open(t *testing.T) *store.Store {
	s, err := store.Open(filepath.Join(t.TempDir(), "v.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// browser follows the sign-in link the way a user finishing Google would.
func browser(link string) error {
	u, err := url.Parse(link)
	if err != nil {
		return err
	}
	q := u.Query()
	go http.Get(q.Get("redirect") + "?" + url.Values{"code": {"c"}, "state": {q.Get("state")}}.Encode())
	return nil
}

func TestSignInAndSync(t *testing.T) {
	fake := &server{email: "a@example.com", rows: map[int64]domain.Entry{}}
	ts := httptest.NewServer(fake)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db := open(t)
	c := &Client{Store: db, Secrets: plain{}}
	text := "written before signing in"
	if err := db.Patch(900, 15, &text, nil); err != nil {
		t.Fatal(err)
	}
	if changed, err := c.Sync(ctx); changed || err != nil {
		t.Fatalf("signed out sync: %v %v", changed, err)
	}
	if err := c.SignIn(ctx, ts.URL+"/", browser); err != nil {
		t.Fatal(err)
	}
	fake.rows[1800] = domain.Entry{SlotStart: 1800, DurationMin: 15, Text: "from the phone", UpdatedAt: 5}
	changed, err := c.Sync(ctx)
	if err != nil || !changed {
		t.Fatalf("sync: changed=%v err=%v", changed, err)
	}
	if fake.rows[900].Text != text {
		t.Fatalf("local entry was not sent: %+v", fake.rows)
	}
	if got, _ := db.Range(time.Unix(0, 0), time.Unix(3600, 0)); len(got) != 2 {
		t.Fatalf("remote entry was not stored: %+v", got)
	}
	if dirty, _ := db.Dirty(10); len(dirty) != 0 {
		t.Fatalf("still dirty: %+v", dirty)
	}
	if changed, err := c.Sync(ctx); changed || err != nil {
		t.Fatalf("nothing new: changed=%v err=%v", changed, err)
	}

	// A revoked session signs out and keeps the entries.
	fake.signedIn = false
	if _, err := c.Sync(ctx); err == nil {
		t.Fatal("expected a sign-in error")
	}
	if s, _ := c.Status(); s.SignedIn || s.Error == "" {
		t.Fatalf("status: %+v", s)
	}
	// Another account must not receive this computer's entries.
	fake.email = "b@example.com"
	if err := c.SignIn(ctx, ts.URL, browser); err == nil {
		t.Fatal("expected the other account to be refused")
	}
}

func TestSyncedKeepsNewerLocalEdit(t *testing.T) {
	db := open(t)
	text := "typed while syncing"
	if err := db.Patch(900, 15, &text, nil); err != nil {
		t.Fatal(err)
	}
	old := domain.Entry{SlotStart: 900, DurationMin: 15, Text: "old", UpdatedAt: 1}
	if changed, err := db.Synced([]domain.Entry{old}, []domain.Entry{old}); changed || err != nil {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	if dirty, _ := db.Dirty(10); len(dirty) != 1 || dirty[0].Text != text {
		t.Fatalf("local edit lost: %+v", dirty)
	}
}

func TestCleanServer(t *testing.T) {
	for in, ok := range map[string]bool{"https://vigil.example.dev/": true, "http://localhost:8787": true, "http://example.com": false, "": false, "vigil.example.dev": false} {
		if _, err := CleanServer(in); (err == nil) != ok {
			t.Errorf("CleanServer(%q) err=%v", in, err)
		}
	}
}
