package project

import (
	"context"
	"net/http"
)

type ctxKey struct{}

func WithProjectID(ctx context.Context, projectID string) context.Context {
	return context.WithValue(ctx, ctxKey{}, projectID)
}

func FromContext(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return DefaultProjectID
}

func (s *Store) Tokenized(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		projectID, err := s.ResolveToken(r.PathValue("token"))
		if err != nil {
			http.Error(w, "invalid ingest token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithProjectID(r.Context(), projectID)))
	})
}

func Default(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(WithProjectID(r.Context(), DefaultProjectID)))
	})
}