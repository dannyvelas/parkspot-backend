package api

import (
	"net/http"
	"strings"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/rs/zerolog/log"
)

type authMiddleware struct {
	jwtService app.JWTService
}

func newAuthMiddleware(jwtService app.JWTService) authMiddleware {
	return authMiddleware{
		jwtService: jwtService,
	}
}

// authenticate verifies that a request carries a valid access token, and
// puts the token's payload in the request's context. It does not decide
// what the resulting actor may do; that is authz's job (see authz/authz.go),
// consulted by the app/ services the handlers call.
func (m authMiddleware) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			respondError(w, r, app.Unauthorized{})
			return
		}

		accessToken := strings.TrimPrefix(authHeader, "Bearer ")
		accessPayload, err := m.jwtService.ParseAccess(accessToken)
		if err != nil {
			respondError(w, r, err)
			return
		}

		w.Header().Set("X-Actor-Id", accessPayload.ID)

		ctx := r.Context()
		loggerWithID := log.Ctx(ctx).With().Str("actor_id", accessPayload.ID).Logger()
		ctxWithLogger := loggerWithID.WithContext(ctx)
		ctxWithPayload := ctxWithAccessPayload(ctxWithLogger, accessPayload)
		updatedReq := r.WithContext(ctxWithPayload)

		next.ServeHTTP(w, updatedReq)
	})
}
