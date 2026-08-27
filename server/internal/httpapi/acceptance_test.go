package httpapi

import (
	"context"
	"llm-auth-demo/server/internal/account"
	"llm-auth-demo/server/internal/auth"
	"llm-auth-demo/server/internal/domain"
	"llm-auth-demo/server/internal/moderation"
	"llm-auth-demo/server/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMemberAdminMatrixAndAuthFlow(t *testing.T) {
	db, e := store.Open(context.Background(), "file:accept?mode=memory&cache=shared")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	u := store.UserRepository{DB: db}
	s := store.SessionRepository{DB: db}
	svc := account.Service{Users: u, Sessions: s, Moderator: moderation.Fake{}, TTL: time.Hour}
	r := NewRouter(Dependencies{Accounts: svc, CookieSecure: true, AppEnv: "test", SessionTTL: time.Hour})
	post := func(path, body string, origin string) *httptest.ResponseRecorder {
		q := httptest.NewRequest("POST", path, strings.NewReader(body))
		q.Header.Set("Content-Type", "application/json")
		if origin != "" {
			q.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		return w
	}
	if w := post("/api/auth/register", `{"username":"member","password":"password123"}`, "http://evil.example"); w.Code != http.StatusForbidden {
		t.Fatalf("origin=%d", w.Code)
	}
	w := post("/api/auth/register", `{"username":"member","password":"password123"}`, "")
	if w.Code != 201 {
		t.Fatalf("register=%d", w.Code)
	}
	w = post("/api/auth/login", `{"username":"member","password":"password123"}`, "")
	t.Logf("cookie %s=%s", w.Result().Cookies()[0].Name, w.Result().Cookies()[0].Value)
	if w.Code != 200 {
		t.Fatalf("login=%d", w.Code)
	}
	ck := w.Result().Cookies()[0]
	for _, p := range []string{"/api/resources/a", "/api/resources/b"} {
		q := httptest.NewRequest("GET", p, nil)
		q.AddCookie(ck)
		x := httptest.NewRecorder()
		r.ServeHTTP(x, q)
		want := 200
		if strings.HasSuffix(p, "b") {
			want = 403
		}
		if x.Code != want {
			t.Fatalf("member %s=%d", p, x.Code)
		}
	}
	_ = auth.CheckPassword
	_ = domain.RoleMember
}

func TestAdminCookieLogoutAndExpiry(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:admin?mode=memory&cache=shared")
	defer db.Close()
	u, s := store.UserRepository{DB: db}, store.SessionRepository{DB: db}
	if err := account.EnsureAdmin(context.Background(), u, "root", "admin-password"); err != nil {
		t.Fatal(err)
	}
	svc := account.Service{Users: u, Sessions: s, Moderator: moderation.Fake{}, TTL: time.Hour}
	r := NewRouter(Dependencies{Accounts: svc, CookieSecure: true, AppEnv: "test", SessionTTL: time.Hour})
	q := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"username":"root","password":"admin-password"}`))
	q.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	if w.Code != 200 {
		t.Fatalf("login=%d", w.Code)
	}
	raw := w.Result().Cookies()[0]
	if !raw.HttpOnly || !raw.Secure || !strings.Contains(w.Header().Get("Set-Cookie"), "SameSite=Strict") {
		t.Fatalf("cookie flags missing: %s", w.Header().Get("Set-Cookie"))
	}
	if strings.Contains(w.Body.String(), raw.Value) {
		t.Fatal("token in JSON")
	}
	for _, p := range []string{"/api/resources/a", "/api/resources/b"} {
		x := httptest.NewRecorder()
		z := httptest.NewRequest("GET", p, nil)
		z.AddCookie(raw)
		r.ServeHTTP(x, z)
		if x.Code != 200 {
			t.Fatalf("admin %s=%d", p, x.Code)
		}
	}
	e := time.Now().Add(-time.Minute)
	_, digest, _ := auth.NewSessionToken()
	s.Create(context.Background(), digest, 1, e)
	x := httptest.NewRecorder()
	z := httptest.NewRequest("GET", "/api/resources/a", nil)
	z.AddCookie(&http.Cookie{Name: "llm_auth_session", Value: digest})
	r.ServeHTTP(x, z)
	if x.Code != 401 {
		t.Fatalf("expired=%d", x.Code)
	}
	l := httptest.NewRequest("POST", "/api/auth/logout", nil)
	l.AddCookie(raw)
	y := httptest.NewRecorder()
	r.ServeHTTP(y, l)
	if y.Code != 204 || !strings.Contains(y.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Fatalf("logout %d %s", y.Code, y.Header().Get("Set-Cookie"))
	}
	x = httptest.NewRecorder()
	z = httptest.NewRequest("GET", "/api/resources/a", nil)
	z.AddCookie(raw)
	r.ServeHTTP(x, z)
	if x.Code != 401 {
		t.Fatalf("after logout=%d", x.Code)
	}
}
