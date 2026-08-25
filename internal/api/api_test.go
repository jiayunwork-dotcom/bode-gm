package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bode-gm/internal/params"
)

func postJSON(t *testing.T, h http.Handler, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandleMarginsOK(t *testing.T) {
	s := New(DefaultConfig())
	rec := postJSON(t, s.Handler(), "/api/margins", params.Request{
		Num: []float64{1}, Den: []float64{1, 3, 2, 0}, Gain: 1, Mode: "coeff",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp params.MarginsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.HasGainCrossover {
		t.Fatal("expected gain crossover")
	}
	if resp.PhaseMargin <= 0 {
		t.Fatalf("PM=%v want positive", resp.PhaseMargin)
	}
}

func TestHandleMarginsImproper(t *testing.T) {
	s := New(DefaultConfig())
	rec := postJSON(t, s.Handler(), "/api/margins", params.Request{
		Num: []float64{1, 0}, Den: []float64{1}, Gain: 1, Mode: "coeff",
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("code=%d want 422", rec.Code)
	}
}

func TestHandleBodeOK(t *testing.T) {
	s := New(DefaultConfig())
	omega := []float64{0.1, 1, 10}
	rec := postJSON(t, s.Handler(), "/api/bode", params.Request{
		Num: []float64{1}, Den: []float64{1, 3, 2, 0}, Gain: 1, Mode: "coeff", Omega: omega,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp params.BodeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.DB) != 3 || len(resp.Deg) != 3 {
		t.Fatalf("lengths %d %d", len(resp.DB), len(resp.Deg))
	}
}

func TestHandleBodeEmptyGrid(t *testing.T) {
	s := New(DefaultConfig())
	rec := postJSON(t, s.Handler(), "/api/bode", params.Request{
		Num: []float64{1}, Den: []float64{1, 3, 2, 0}, Gain: 1, Mode: "coeff",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code=%d want 400", rec.Code)
	}
}

func TestHandleMethodNotAllowed(t *testing.T) {
	s := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/margins", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d want 405", rec.Code)
	}
}

func TestHandleHealth(t *testing.T) {
	s := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d", rec.Code)
	}
}
