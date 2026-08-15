package middleware

import (
	"context"
	appErr "goVkMessanger/internal/errors"
	"goVkMessanger/internal/platform/httpx"
	"net/http"

	"github.com/google/uuid"
)

type contextKey string

const ActorIDKey = "actor_id"

func Actor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("X-User-ID")
		if raw == "" {
			httpx.Error(w, appErr.BadRequest("missing_actor", "X-User-ID header is required"))
			return
		}
		id, err := uuid.Parse(raw)
		if err != nil {
			httpx.Error(w, appErr.BadRequest("missing_actor", "X-User-ID header is required"))
			return
		}
		ctx := context.WithValue(r.Context(), ActorIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}
func GetActorID(r *http.Request) uuid.UUID {
	v := r.Context().Value(ActorIDKey)
	if id, ok := v.(uuid.UUID); ok {
		return id
	}
	return uuid.Nil
}
