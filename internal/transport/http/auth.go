package http

import (
	"net/http"
	"strings"
)

type AuthConfig struct {
	AdminBearerToken string
}

func adminAuthMiddleware(config AuthConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(config.AdminBearerToken) == "" {
			next.ServeHTTP(w, r)
			return
		}

		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		expected := "Bearer " + config.AdminBearerToken
		if auth != expected {
			writeError(w, http.StatusUnauthorized, "当前请求缺少有效的管理权限。")
			return
		}

		next.ServeHTTP(w, r)
	})
}
