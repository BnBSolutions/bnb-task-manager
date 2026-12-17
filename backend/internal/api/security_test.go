package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
	"github.com/BnBSolutions/bnb-task-manager/backend/internal/telegram"
)

func TestFilesAndCSRF(t *testing.T) {
	srv, c := adminClient(t)
	var p store.Project
	c.do("POST", "/api/projects", map[string]any{"name": "Docs"}, 201, &p)

	// File upload and download.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("project_id", fmt_("%d", p.ID))
	_ = mw.WriteField("kind", "contract")
	fw, _ := mw.CreateFormFile("file", "contract.pdf")
	_, _ = fw.Write([]byte("%PDF-1.4 test"))
	_ = mw.Close()
	req, _ := http.NewRequest("POST", srv.URL+"/api/files", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Requested-With", "bnb")
	resp, err := c.http.Do(req)
	if err != nil || resp.StatusCode != 201 {
		t.Fatalf("upload failed: %v %v", err, resp.StatusCode)
	}
	var up struct{ ID int64 }
	_ = json.NewDecoder(resp.Body).Decode(&up)
	resp.Body.Close()
	resp, _ = c.http.Get(srv.URL + fmt_("/api/files/%d", up.ID))
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "%PDF-1.4 test" || !strings.Contains(resp.Header.Get("Content-Disposition"), "contract.pdf") {
		t.Fatalf("download wrong: %q %q", body, resp.Header.Get("Content-Disposition"))
	}

	// Requests without the CSRF header are refused.
	req, _ = http.NewRequest("DELETE", srv.URL+fmt_("/api/projects/%d", p.ID), nil)
	resp, _ = c.http.Do(req)
	if resp.StatusCode != 403 {
		t.Fatalf("csrf check missing: %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestLoginLimitIgnoresForwardedFor(t *testing.T) {
	srv := newServer(t)
	body := `{"email":"ion@example.com","password":"wrong-pass"}`
	last := 0
	for i := range 11 {
		req, _ := http.NewRequest("POST", srv.URL+"/api/auth/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Requested-With", "bnb")
		req.Header.Set("X-Forwarded-For", fmt_("10.0.0.%d", i)) // a different fake address each time
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		last = resp.StatusCode
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("11th attempt with a faked address: got %d, want 429", last)
	}
}

func TestNotifyPrefs(t *testing.T) {
	_, c := adminClient(t)
	// Notification preferences.
	var me store.User
	c.do("GET", "/api/auth/me", nil, 200, &me)
	if !me.NotifyOwn || len(me.NotifyCategories) != len(telegram.Categories) {
		t.Fatalf("notify defaults: %+v", me)
	}
	c.do("PATCH", "/api/auth/me", map[string]any{"notify_categories": []string{"money", "tasks", "money"}, "notify_own": false}, 200, &me)
	if strings.Join(me.NotifyCategories, ",") != "money,tasks" || me.NotifyOwn {
		t.Fatalf("notify prefs: %+v", me)
	}
	c.do("PATCH", "/api/auth/me", map[string]any{"notify_categories": []string{"gossip"}}, 400, nil)
}
