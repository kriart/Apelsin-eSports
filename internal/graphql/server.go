package graphql

import (
	"context"
	"net/http"
	"net/http/httptest"

	"apelsin-esports/internal/auth"
	"apelsin-esports/internal/graphql/generated"

	gql "github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/playground"
)

func NewHandlers(resolver *Resolver) (http.Handler, http.Handler) {
	server := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))
	server.Use(extension.FixedComplexityLimit(200))
	server.AroundOperations(func(ctx context.Context, next gql.OperationHandler) gql.ResponseHandler {
		execCtx := ctx
		if resolver != nil && resolver.auth != nil {
			sessionState := auth.SessionStateFromContext(execCtx)
			if !sessionState.Authenticated && gql.HasOperationContext(execCtx) {
				opCtx := gql.GetOperationContext(execCtx)
				req := httptest.NewRequest(http.MethodPost, "http://localhost/graphql", nil)
				req = req.WithContext(execCtx)
				req.Header = opCtx.Headers.Clone()
				rec := httptest.NewRecorder()
				if resolvedState, err := resolver.auth.OptionalSession(req, rec); err == nil && resolvedState.Authenticated {
					execCtx = auth.ContextWithSessionState(execCtx, resolvedState)
				}
			}
		}
		return next(execCtx)
	})

	graphHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if resolver != nil && resolver.auth != nil {
			if sessionState, err := resolver.auth.OptionalSession(r, w); err == nil && sessionState.Authenticated {
				r = r.WithContext(auth.ContextWithSessionState(r.Context(), sessionState))
			}
		}
		server.ServeHTTP(w, r)
	})

	playgroundHandler := playground.Handler("Apelsin eSports GraphQL", "/graphql")
	return graphHandler, playgroundHandler
}
