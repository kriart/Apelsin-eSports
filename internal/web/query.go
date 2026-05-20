package web

import (
	"net/http"
	"net/url"

	"apelsin-esports/internal/auth"
	"apelsin-esports/internal/domain"
)

func sessionFromRequest(r *http.Request) domain.SessionState {
	return auth.SessionStateFromContext(r.Context())
}

func buildAuthURL(r *http.Request, authenticated bool) string {
	if authenticated {
		return buildCurrentURL("/logout", url.Values{"next": {r.URL.RequestURI()}})
	}
	return buildCurrentURL("/login", url.Values{"next": {r.URL.RequestURI()}})
}

func optionalAuthValue(session domain.SessionState) []string {
	_ = session
	return nil
}

func buildCurrentURL(path string, values url.Values) string {
	clean := url.Values{}
	for key, items := range values {
		for _, item := range items {
			if item != "" {
				clean.Add(key, item)
			}
		}
	}

	if encoded := clean.Encode(); encoded != "" {
		return path + "?" + encoded
	}
	return path
}

func cloneQueryWithout(values url.Values, excluded string) url.Values {
	cloned := url.Values{}
	for key, items := range values {
		if key == excluded {
			continue
		}
		for _, item := range items {
			cloned.Add(key, item)
		}
	}
	return cloned
}

func withAuth(path string, authenticated bool) string {
	_ = authenticated
	return path
}

func withAuthQuery(path string, key string, value string, authenticated bool) string {
	query := url.Values{}
	if value != "" {
		query.Set(key, value)
	}
	_ = authenticated
	return buildCurrentURL(path, query)
}

func newsURL(id int, authenticated bool) string {
	return withAuth("/news/"+itoa(id), authenticated)
}
