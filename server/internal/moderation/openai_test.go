package moderation

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientParsesStrictJSON(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"{\"allowed\":true,\"category\":\"none\",\"reason\":\"ok\"}"}}]}`))
	}))
	defer s.Close()
	d, e := (Client{BaseURL: s.URL, Model: "fake", APIKey: "x", HTTP: s.Client()}).Moderate(context.Background(), "alice")
	if e != nil || !d.Allowed {
		t.Fatalf("%v %+v", e, d)
	}
}
func TestClientRejectsInvalidDecisions(t *testing.T) {
	for _, body := range []string{`{"choices":[{"message":{"content":"{\"allowed\":true,\"category\":\"hate\",\"reason\":\"x\"}"}}]}`, `{"choices":[{"message":{"content":"{\"allowed\":false,\"category\":\"none\",\"reason\":\"x\"}"}}]}`, `{"choices":[{"message":{"content":"not-json"}}]}`} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
		_, e := (Client{BaseURL: s.URL, Model: "fake", APIKey: "x", HTTP: s.Client()}).Moderate(context.Background(), "x")
		s.Close()
		if e != ErrInvalidResponse {
			t.Fatalf("expected invalid response, got %v", e)
		}
	}
}
