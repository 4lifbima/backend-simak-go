package middleware

import (
	"context"
	"net/http"
	"strings"

	"sim-akademik/utils"
)

type contextKey string

const (
	UserClaimsKey contextKey = "user_claims"
	RawTokenKey   contextKey = "raw_token"
)

type AuthMiddleware struct {
	JWTSecret string
	Blacklist *utils.TokenBlacklist
}

func (a *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		if header == "" || !strings.HasPrefix(strings.ToLower(header), "bearer ") {
			utils.WriteError(w, http.StatusUnauthorized, "Token autentikasi tidak ditemukan. Silakan login terlebih dahulu.")
			return
		}

		tokenStr := strings.TrimSpace(header[7:])
		if tokenStr == "" {
			utils.WriteError(w, http.StatusUnauthorized, "Format token autentikasi tidak valid.")
			return
		}

		if a.Blacklist != nil && a.Blacklist.IsRevoked(tokenStr) {
			utils.WriteError(w, http.StatusUnauthorized, "Sesi Anda telah berakhir. Silakan login kembali.")
			return
		}

		claims, err := utils.ParseToken(a.JWTSecret, tokenStr)
		if err != nil {
			utils.WriteError(w, http.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa.")
			return
		}

		ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
		ctx = context.WithValue(ctx, RawTokenKey, tokenStr)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func GetClaims(r *http.Request) (*utils.JWTClaims, bool) {
	claims, ok := r.Context().Value(UserClaimsKey).(*utils.JWTClaims)
	return claims, ok
}

func GetRawToken(r *http.Request) string {
	token, _ := r.Context().Value(RawTokenKey).(string)
	return token
}

