package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	NewRouter(Dependencies{}).ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != "{\"status\":\"ok\"}" {
		t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
	}
}
