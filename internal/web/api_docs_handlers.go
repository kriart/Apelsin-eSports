package web

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	docs "apelsin-esports/docs"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func (s *Site) swaggerUIHandler() http.Handler {
	return httpSwagger.Handler(
		httpSwagger.URL("/api/docs/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("list"),
		httpSwagger.DomID("swagger-ui"),
	)
}

func (s *Site) handleOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("docs", "swagger.yaml"))
}

func (s *Site) handleSwaggerSpecJSON(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if forwardedProto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); forwardedProto != "" {
		scheme = forwardedProto
	} else if r.TLS != nil {
		scheme = "https"
	}

	docs.SwaggerInfo.Host = r.Host
	docs.SwaggerInfo.Schemes = []string{scheme}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = fmt.Fprint(w, docs.SwaggerInfo.ReadDoc())
}

func (s *Site) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/api/docs/index.html", http.StatusTemporaryRedirect)
}
