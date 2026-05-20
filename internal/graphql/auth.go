package graphql

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"

	appauth "apelsin-esports/internal/auth"
	"apelsin-esports/internal/domain"
	"apelsin-esports/internal/users"

	gql "github.com/99designs/gqlgen/graphql"
)

func (r *Resolver) requireAuthenticated(ctx context.Context) (domain.SessionState, error) {
	session := appauth.SessionStateFromContext(ctx)
	if session.Authenticated {
		return session, nil
	}

	if r != nil && r.auth != nil && gql.HasOperationContext(ctx) {
		opCtx := gql.GetOperationContext(ctx)
		req := httptest.NewRequest(http.MethodGet, "http://localhost/graphql", nil)
		req.Header = opCtx.Headers.Clone()
		rec := httptest.NewRecorder()
		session, err := r.auth.OptionalSession(req, rec)
		if err == nil && session.Authenticated {
			return session, nil
		}
	}

	return domain.SessionState{}, errors.New("authentication required")
}

func (r *Resolver) requireAdmin(ctx context.Context) (domain.SessionState, error) {
	session, err := r.requireAuthenticated(ctx)
	if err != nil {
		return domain.SessionState{}, err
	}
	if session.Role != users.RoleAdmin {
		return domain.SessionState{}, errors.New("forbidden")
	}
	return session, nil
}
