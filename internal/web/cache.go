package web

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
)

func applyConditionalCaching(w http.ResponseWriter, r *http.Request, body []byte, cacheControl string) bool {
	if r == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}

	etag := buildETag(body)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", cacheControl)

	if weakETagMatch(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return true
	}
	return false
}

func buildETag(body []byte) string {
	sum := sha256.Sum256(body)
	return `"` + hex.EncodeToString(sum[:]) + `"`
}

func weakETagMatch(header string, current string) bool {
	current = normalizeETag(current)
	if current == "" {
		return false
	}

	for _, candidate := range strings.Split(header, ",") {
		token := strings.TrimSpace(candidate)
		if token == "*" {
			return true
		}
		if normalizeETag(token) == current {
			return true
		}
	}
	return false
}

func normalizeETag(value string) string {
	trimmed := strings.TrimSpace(value)
	if strings.HasPrefix(trimmed, "W/") || strings.HasPrefix(trimmed, "w/") {
		trimmed = strings.TrimSpace(trimmed[2:])
	}
	return trimmed
}
