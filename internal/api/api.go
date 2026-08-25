package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"bode-gm/internal/bode"
	"bode-gm/internal/margin"
	"bode-gm/internal/params"
	"bode-gm/internal/tf"
)

type Server struct {
	mux    *http.ServeMux
	addr   string
	webDir string
}

type Config struct {
	Addr   string
	WebDir string
}

func DefaultConfig() Config {
	return Config{Addr: ":8080", WebDir: "web"}
}

func New(cfg Config) *Server {
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr, webDir: cfg.WebDir}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/margins", s.handleMargins)
	s.mux.HandleFunc("/api/bode", s.handleBode)
	s.mux.HandleFunc("/api/health", s.handleHealth)
	if s.webDir != "" {
		fs := http.FileServer(http.Dir(s.webDir))
		s.mux.Handle("/", fs)
	}
	s.registerInfo()
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleMargins(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req params.Request
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := req.ToTF()
	if err != nil {
		_ = tf.BindBadTF(err)
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	m, err := margin.Compute(t, 1e-4, 1e4, 4000)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, params.MarginsResponse{
		GainCrossover:     m.GainCrossover,
		PhaseCrossover:    m.PhaseCrossover,
		PhaseMargin:       m.PhaseMargin,
		GainMargin:        m.GainMargin,
		GainMarginDB:      m.GainMarginDB,
		Stable:            m.Stable,
		HasGainCrossover:  m.HasGainCrossover,
		HasPhaseCrossover: m.HasPhaseCrossover,
	})
}

func (s *Server) handleBode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req params.Request
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := params.ValidateBode(req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := req.ToTF()
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	data, err := bode.Compute(t, req.Omega)
	if err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, params.BodeResponse{Omega: data.Omega, DB: data.DB, Deg: data.Deg})
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10*1024*1024))
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
