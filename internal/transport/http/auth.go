package http

import (
	"net/http"
	"strings"
)

type AuthConfig struct {
	BearerToken string
}

func bearerAuthMiddleware(config AuthConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(config.BearerToken) == "" {
			next.ServeHTTP(w, r)
			return
		}

		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		expected := "Bearer " + config.BearerToken
		if auth != expected {
			writeError(w, http.StatusUnauthorized, "当前请求缺少有效的管理权限。")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func adminAuthMiddleware(config AuthConfig, next http.Handler) http.Handler {
	return bearerAuthMiddleware(config, next)
}

func reviewAuthMiddleware(config AuthConfig, next http.Handler) http.Handler {
	return bearerAuthMiddleware(config, next)
}
