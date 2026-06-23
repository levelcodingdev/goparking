package middleware

import (
	"context"
	"net/http"

	"github.com/levelcodingdev/goparking/internal/types"
)

func AdminOnly(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		role, ok := r.Context().Value(types.RoleKey).(string)

		if !ok || role != "admin" {
			http.Error(
				w,
				"forbidden",
				http.StatusForbidden,
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func UserIDFromContext(
	ctx context.Context,
) (int64, bool) {

	userID, ok := ctx.Value(
		types.UserIDKey,
	).(int64)

	return userID, ok
}
