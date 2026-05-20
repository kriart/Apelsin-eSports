package web

import (
	"net/http"
	"strings"
)

func (s *Site) requireAuthenticatedPage(next http.HandlerFunc) http.HandlerFunc {
	if s.auth == nil {
		return serviceUnavailableHandler
	}
	return s.auth.RequireAuthenticatedPage(next)
}

func (s *Site) requireAdminPage(next http.HandlerFunc) http.HandlerFunc {
	if s.auth == nil {
		return serviceUnavailableHandler
	}
	return s.auth.RequireAdminPage(next)
}

func (s *Site) requireAuthenticatedAPI(next http.HandlerFunc) http.HandlerFunc {
	if s.auth == nil {
		return serviceUnavailableAPIHandler
	}
	return s.auth.RequireAuthenticatedAPI(next)
}

func (s *Site) requireAdminAPI(next http.HandlerFunc) http.HandlerFunc {
	if s.auth == nil {
		return serviceUnavailableAPIHandler
	}
	return s.auth.RequireAdminAPI(next)
}

func serviceUnavailableHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "authentication is not configured", http.StatusServiceUnavailable)
}

func serviceUnavailableAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte("{\"error\":\"authentication is not configured\"}\n"))
}

func safeNextPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw[0] != '/' || strings.HasPrefix(raw, "//") {
		return "/"
	}
	return raw
}
