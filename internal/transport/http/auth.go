package http

import (
	"strings"

	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
)

type AuthConfig struct {
	BearerToken string
}

func bearerAuthMiddleware(config AuthConfig) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		if strings.TrimSpace(config.BearerToken) == "" {
			c.Next(ctx)
			return
		}

		auth := strings.TrimSpace(string(c.GetHeader("Authorization")))
		expected := "Bearer " + config.BearerToken
		if auth != expected {
			c.AbortWithStatusJSON(consts.StatusUnauthorized, responseEnvelope{
				Message: "当前请求缺少有效的管理权限。",
			})
			return
		}

		c.Next(ctx)
	}
}

func adminAuthMiddleware(config AuthConfig) app.HandlerFunc {
	return bearerAuthMiddleware(config)
}

func reviewAuthMiddleware(config AuthConfig) app.HandlerFunc {
	return bearerAuthMiddleware(config)
}
