package httpapi

import (
	"context"
	"llm-auth-demo/server/internal/account"
	"llm-auth-demo/server/internal/moderation"
	"llm-auth-demo/server/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAnonymousResourcesUnauthorized(t *testing.T) {
	db, e := store.Open(context.Background(), "file:matrix?mode=memory&cache=shared")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	svc := account.Service{Users: store.UserRepository{DB: db}, Sessions: store.SessionRepository{DB: db}, Moderator: moderation.Fake{}, TTL: time.Hour}
	r := NewRouter(Dependencies{Accounts: svc, AppEnv: "test"})
	for _, p := range []string{"/api/resources/a", "/api/resources/b"} {
		q := httptest.NewRequest("GET", p, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s=%d", p, w.Code)
		}
	}
}
