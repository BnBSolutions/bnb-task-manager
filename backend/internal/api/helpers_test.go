package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/api"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/auth"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/config"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/db"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

// newServer starts the API on a clean database. It needs TEST_DATABASE_URL,
// pointing at a database the test may wipe.
func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	st := store.New(pool)
	hash, _ := auth.HashPassword("secret-pass")
	if _, err := st.CreateUser(ctx, store.NewUser{Name: "Ion", Email: "ion@example.com", PasswordHash: hash, IsDeveloper: true}); err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("Europe/Chisinau")
	cfg := config.Config{Location: loc, DayCapacityMinutes: 480, MaxUploadBytes: 1 << 20, PublicURL: "http://test"}
	log := slog.New(slog.NewTextHandler(testWriter{t}, nil))
	n := telegram.NewNotifier("", st, log, loc, cfg.PublicURL, 11)
	srv := httptest.NewServer(api.New(cfg, st, n, log, nil).Handler())
	t.Cleanup(srv.Close)
	return srv
}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path string, body any, want int, out any) {
	c.t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, r)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Requested-With", "bnb")
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, resp.StatusCode, want, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			c.t.Fatalf("%s %s: decode: %v: %s", method, path, err, data)
		}
	}
}

// adminClient starts a fresh server and logs the admin in.
func adminClient(t *testing.T) (*httptest.Server, *client) {
	t.Helper()
	srv := newServer(t)
	c := newClient(t, srv.URL)
	c.do("POST", "/api/auth/login", map[string]string{"email": "ion@example.com", "password": "secret-pass"}, 200, nil)
	return srv, c
}

func mustLoc() *time.Location {
	l, _ := time.LoadLocation("Europe/Chisinau")
	return l
}

func fmt_(format string, a ...any) string { return fmt.Sprintf(format, a...) }

type testWriter struct{ t interface{ Log(...any) } }

func (w testWriter) Write(p []byte) (int, error) { w.t.Log(string(p)); return len(p), nil }
