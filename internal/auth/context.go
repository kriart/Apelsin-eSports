package auth

import (
	"context"

	"apelsin-esports/internal/domain"
)

type contextKey string

const sessionStateContextKey contextKey = "auth.sessionState"

func withSessionState(ctx context.Context, session domain.SessionState) context.Context {
	return context.WithValue(ctx, sessionStateContextKey, session)
}

func ContextWithSessionState(ctx context.Context, session domain.SessionState) context.Context {
	return withSessionState(ctx, session)
}

func SessionStateFromContext(ctx context.Context) domain.SessionState {
	if ctx == nil {
		return domain.SessionState{}
	}
	if value, ok := ctx.Value(sessionStateContextKey).(domain.SessionState); ok {
		return value
	}
	return domain.SessionState{}
}
