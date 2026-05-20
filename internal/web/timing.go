package web

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type timingContextKey struct{}

func withTiming(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startedAt := time.Now()
		r = r.WithContext(context.WithValue(r.Context(), timingContextKey{}, startedAt))
		next.ServeHTTP(&timingResponseWriter{ResponseWriter: w, startedAt: startedAt}, r)
	})
}

type timingResponseWriter struct {
	http.ResponseWriter
	startedAt time.Time
	wrote     bool
}

func (w *timingResponseWriter) WriteHeader(statusCode int) {
	if !w.wrote {
		w.Header().Set("X-Elapsed-Time", formatElapsedDuration(time.Since(w.startedAt)))
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *timingResponseWriter) Write(data []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(data)
}

func requestElapsed(r *http.Request) time.Duration {
	if r == nil {
		return 0
	}
	startedAt, _ := r.Context().Value(timingContextKey{}).(time.Time)
	if startedAt.IsZero() {
		return 0
	}
	return time.Since(startedAt)
}

func formatElapsedDuration(value time.Duration) string {
	if value <= 0 {
		return "1µs"
	}
	if value < time.Millisecond {
		return fmt.Sprintf("%dµs", value.Microseconds())
	}
	return fmt.Sprintf("%dms", value.Milliseconds())
}
