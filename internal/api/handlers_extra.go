package api

import "net/http"

type RouteInfo struct {
	Path   string `json:"path"`
	Method string `json:"method"`
	Doc    string `json:"doc"`
}

type InfoPayload struct {
	Name    string      `json:"name"`
	Version string      `json:"version"`
	Routes  []RouteInfo `json:"routes"`
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	info := InfoPayload{
		Name:    "bode-gm",
		Version: "1.0.0",
		Routes: []RouteInfo{
			{Path: "/api/margins", Method: "POST", Doc: "gain/phase margins from a transfer function"},
			{Path: "/api/bode", Method: "POST", Doc: "Bode magnitude/phase over a frequency grid"},
			{Path: "/api/health", Method: "GET", Doc: "liveness probe"},
		},
	}
	writeJSON(w, info)
}

func (s *Server) registerInfo() {
	s.mux.HandleFunc("/api/info", s.handleInfo)
}
