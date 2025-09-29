package sake_middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/axllr8tr/sake-backend/internal/core/user"
)

const (
	AuthUserID = "sake.auth.uid"
	AuthToken  = "sake.auth.token"
)

func IsAuthenticated(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			userIdString := r.Header.Get("X-Sake-UID")
			authHeader := r.Header.Get("Authorization")

			userID, err := strconv.ParseInt(userIdString, 10, 64)

			if err != nil || !strings.HasPrefix(authHeader, "Bearer ") {
				writeUnauthorized(w)
				return
			}

			token := strings.TrimPrefix(authHeader, "Bearer ")
			tokenOk := sake_user.ValidateToken(userID, []byte(token))

			if !tokenOk {
				writeUnauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), AuthUserID, userID)
			ctx = context.WithValue(ctx, AuthToken, token)

			reqNew := r.WithContext(ctx)
			next.ServeHTTP(w, reqNew)
		},
	)
}
