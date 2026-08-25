package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleInfo(t *testing.T) {
	s := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d", rec.Code)
	}
	body := rec.Body.String()
	if len(body) == 0 {
		t.Fatal("empty info body")
	}
}
