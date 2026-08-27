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
	r := NewRouter(Dependencies{Accounts: svc, CookieSecure: true})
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
	if w.Code != 200 {
		t.Fatalf("login=%d", w.Code)
	}
	ck := w.Result().Cookies()[0]
	for _, p := range []string{"/api/resource/a", "/api/resource/b"} {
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
