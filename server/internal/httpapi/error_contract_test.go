package httpapi

import (
	"context"
	"encoding/json"
	"llm-auth-demo/server/internal/account"
	"llm-auth-demo/server/internal/moderation"
	"llm-auth-demo/server/internal/store"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestErrorContractAndInvalidInput(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:errors?mode=memory&cache=shared")
	defer db.Close()
	svc := account.Service{Users: store.UserRepository{DB: db}, Sessions: store.SessionRepository{DB: db}, Moderator: moderation.Fake{}, TTL: time.Hour}
	r := NewRouter(Dependencies{Accounts: svc, AppEnv: "test"})
	cases := []struct {
		body   string
		status int
		code   string
	}{{`{"username":"x","password":"1234567890"}`, 400, "invalid_input"}, {`{"username":"valid","password":"123456789"}`, 400, "invalid_input"}, {`{`, 400, "invalid_request"}}
	for _, tc := range cases {
		q := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(tc.body))
		q.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		var out map[string]map[string]string
		json.NewDecoder(w.Body).Decode(&out)
		if w.Code != tc.status || out["error"]["code"] != tc.code {
			t.Fatalf("got %d %#v", w.Code, out)
		}
	}
	q := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"username":"x","password":"wrongwrong"}`))
	q.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, q)
	if w.Code != 401 || !strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("login %d %s", w.Code, w.Body)
	}
	q = httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{"username":"x","password":"wrongwrong"}`))
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("Origin", "http://evil")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, q)
	if w.Code != 403 || !strings.Contains(w.Body.String(), `"error"`) {
		t.Fatalf("origin %d %s", w.Code, w.Body)
	}
}
