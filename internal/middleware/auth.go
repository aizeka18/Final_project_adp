package middleware

import (
	"context"
	"net/http"

	"pet_store_platform/internal/config"
	"pet_store_platform/internal/utils"
)

type ctxKey string

const userIDKey ctxKey = "userID"

// WithAuthContext reads session cookie (if exists) and injects userID into context.
// It does NOT block access. Useful for /api/me and public pages.
func WithAuthContext(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, ok := readSessionUserID(r, cfg)
		if ok && uid > 0 {
			ctx := context.WithValue(r.Context(), userIDKey, uid)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth blocks request if user is not authenticated.
func RequireAuth(cfg config.Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, ok := readSessionUserID(r, cfg)
		if !ok || uid <= 0 {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, uid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserID returns userID from context.
func GetUserID(r *http.Request) (int64, bool) {
	v := r.Context().Value(userIDKey)
	if v == nil {
		return 0, false
	}
	uid, ok := v.(int64)
	return uid, ok
}

func readSessionUserID(r *http.Request, cfg config.Config) (int64, bool) {
	c, err := r.Cookie(cfg.SessionName)
	if err != nil || c == nil || c.Value == "" {
		return 0, false
	}

	uid, ok := utils.GetSessionUserID(c.Value)
	if !ok {
		return 0, false
	}

	return uid, true
}
