package httpserver_test

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/dual-wield-dev/alexandria-model-mobile/internal/auth"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/config"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/email"
	httpserver "github.com/dual-wield-dev/alexandria-model-mobile/internal/http"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/notes"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/store/sqlite"
	"github.com/dual-wield-dev/alexandria-model-mobile/internal/tasks"
	"github.com/rs/zerolog"
)

type testApp struct {
	handler http.Handler
	mail    *email.LogSender
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	db, err := sqlite.Open(filepath.Join(t.TempDir(), "amm.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	logger := zerolog.Nop()
	mail := &email.LogSender{Log: logger}
	cfg := config.Config{Version: "test", CookieSecure: false, LogLevel: "disabled"}
	authSvc := &auth.Service{Store: db, Mail: mail, Pepper: "test-pepper", SessionTTL: time.Hour, CodeTTL: 10 * time.Minute, Log: logger}
	assets := fstest.MapFS{"index.html": {Data: []byte("<html>ok</html>")}}
	srv := httpserver.New(cfg, db, authSvc, &tasks.Service{Store: db, Log: logger}, &notes.Service{Store: db, Log: logger}, fs.FS(assets))
	return &testApp{handler: srv.Handler(), mail: mail}
}

func (a *testApp) do(t *testing.T, method, path string, body any, cookie *http.Cookie, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func (a *testApp) login(t *testing.T, emailAddr string) *http.Cookie {
	t.Helper()
	rec := a.do(t, http.MethodPost, "/api/auth/request-code", map[string]string{"email": emailAddr}, nil, "")
	if rec.Code != 200 {
		t.Fatalf("request-code %d %s", rec.Code, rec.Body.String())
	}
	rec = a.do(t, http.MethodPost, "/api/auth/verify", map[string]string{"email": emailAddr, "code": a.mail.LastCode}, nil, "")
	if rec.Code != 200 {
		t.Fatalf("verify %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName {
			return c
		}
	}
	t.Fatal("missing session cookie")
	return nil
}

func TestOpsEndpoints(t *testing.T) {
	app := newTestApp(t)
	for _, path := range []string{"/healthz", "/version", "/api/openapi.json", "/api/capabilities"} {
		rec := app.do(t, http.MethodGet, path, nil, nil, "")
		if rec.Code != 200 {
			t.Fatalf("%s => %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAuthAndTaskIdempotency(t *testing.T) {
	app := newTestApp(t)
	cookie := app.login(t, "pat@example.com")

	payload := map[string]any{"client_id": "c-task-1", "title": "Write tests", "priority": "high"}
	rec := app.do(t, http.MethodPost, "/api/tasks", payload, cookie, "")
	if rec.Code != 201 {
		t.Fatalf("create %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	id := created["id"].(string)

	rec = app.do(t, http.MethodPost, "/api/tasks", payload, cookie, "")
	if rec.Code != 200 {
		t.Fatalf("idempotent create %d %s", rec.Code, rec.Body.String())
	}
	var again map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &again)
	if again["id"] != id {
		t.Fatalf("idempotent id mismatch")
	}

	rec = app.do(t, http.MethodPatch, "/api/tasks/"+id, map[string]any{"completed": true}, cookie, "")
	if rec.Code != 200 {
		t.Fatalf("patch %d %s", rec.Code, rec.Body.String())
	}

	rec = app.do(t, http.MethodPost, "/api/auth/keys", map[string]string{"name": "bot"}, cookie, "")
	if rec.Code != 201 {
		t.Fatalf("create key %d %s", rec.Code, rec.Body.String())
	}
	var keyResp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &keyResp)
	secret := keyResp["secret"].(string)

	rec = app.do(t, http.MethodGet, "/api/tasks", nil, nil, secret)
	if rec.Code != 200 {
		t.Fatalf("bearer list %d %s", rec.Code, rec.Body.String())
	}
	rec = app.do(t, http.MethodGet, "/api/capabilities", nil, nil, secret)
	var caps map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &caps)
	if caps["role"] != "agent" {
		t.Fatalf("role = %v", caps["role"])
	}
	rec = app.do(t, http.MethodGet, "/api/auth/keys", nil, nil, secret)
	if rec.Code != 403 {
		t.Fatalf("agent keys should be forbidden, got %d", rec.Code)
	}
}

func TestNotesCRUD(t *testing.T) {
	app := newTestApp(t)
	cookie := app.login(t, "notes@example.com")
	rec := app.do(t, http.MethodPost, "/api/notes", map[string]any{"client_id": "n1", "title": "Hello", "content": "World", "pinned": true}, cookie, "")
	if rec.Code != 201 {
		t.Fatalf("create note %d %s", rec.Code, rec.Body.String())
	}
	var note map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &note)
	id := note["id"].(string)
	rec = app.do(t, http.MethodGet, "/api/notes/"+id, nil, cookie, "")
	if rec.Code != 200 {
		t.Fatalf("get note %d", rec.Code)
	}
	rec = app.do(t, http.MethodDelete, "/api/notes/"+id, nil, cookie, "")
	if rec.Code != 200 {
		t.Fatalf("delete note %d", rec.Code)
	}
}

func TestLockoutAndCooldown(t *testing.T) {
	app := newTestApp(t)
	rec := app.do(t, http.MethodPost, "/api/auth/request-code", map[string]string{"email": "lock@example.com"}, nil, "")
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	rec = app.do(t, http.MethodPost, "/api/auth/request-code", map[string]string{"email": "lock@example.com"}, nil, "")
	if rec.Code != 429 {
		t.Fatalf("expected cooldown, got %d", rec.Code)
	}
	for i := 0; i < 5; i++ {
		rec = app.do(t, http.MethodPost, "/api/auth/verify", map[string]string{"email": "lock@example.com", "code": "000000"}, nil, "")
	}
	if rec.Code != 429 {
		t.Fatalf("expected lockout, got %d %s", rec.Code, rec.Body.String())
	}
}
