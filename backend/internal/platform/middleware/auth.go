package middleware

import (
	"context"
	"net/http"

	"github.com/apex-gym-erp/backend/internal/platform/auth"
	"github.com/apex-gym-erp/backend/internal/platform/httputil"
)

type contextKey string

const (
	ContextKeyUserID    contextKey = "userID"
	ContextKeyEmail     contextKey = "email"
	ContextKeyRolCodigo contextKey = "rolCodigo"
)

// RequireAuth extrae y valida el JWT de la cookie auth_token.
func RequireAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("auth_token")
			if err != nil || cookie.Value == "" {
				httputil.WriteError(w, r, httputil.Unauthorized("Token de autenticación requerido"))
				return
			}

			claims, err := auth.ValidateToken(cookie.Value, jwtSecret)
			if err != nil {
				httputil.WriteError(w, r, httputil.Unauthorized("Token de autenticación inválido o expirado"))
				return
			}

			ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID)
			ctx = context.WithValue(ctx, ContextKeyEmail, claims.Email)
			ctx = context.WithValue(ctx, ContextKeyRolCodigo, claims.RolCodigo)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole valida que el rol del usuario en contexto pertenezca a la lista de roles permitidos.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rol, ok := r.Context().Value(ContextKeyRolCodigo).(string)
			if !ok {
				httputil.WriteError(w, r, httputil.Forbidden("No autorizado"))
				return
			}

			allowed := false
			for _, allowedRol := range roles {
				if rol == allowedRol {
					allowed = true
					break
				}
			}

			if !allowed {
				httputil.WriteError(w, r, httputil.Forbidden("Acceso denegado para este rol"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// GetUserID helper para extraer userID del contexto.
func GetUserID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(ContextKeyUserID).(int64)
	return id, ok
}

// GetRolCodigo helper para extraer rol del contexto.
func GetRolCodigoFromContext(ctx context.Context) (string, bool) {
	rol, ok := ctx.Value(ContextKeyRolCodigo).(string)
	return rol, ok
}
