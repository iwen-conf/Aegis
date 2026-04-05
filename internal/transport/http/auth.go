package http

import (
	"context"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const scopeHeaderName = "X-Aegis-Scope-ID"

type AuthConfig struct {
	Principals []AuthPrincipal
}

type AuthPrincipal struct {
	PrincipalID string
	DisplayName string
	Token       string
	Role        domain.AuthRole
	ScopeIDs    []string
}

type authRequirement int

const (
	authRequirementReview authRequirement = iota
	authRequirementAdmin
)

type authContextKey string

const accessPrincipalContextKey authContextKey = "aegis.access_principal"

func authMiddleware(config AuthConfig, requirement authRequirement) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		if !config.enabled() {
			c.Next(withPrincipal(ctx, demoPrincipal(strings.TrimSpace(string(c.GetHeader(scopeHeaderName))))))
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(c.GetHeader("Authorization"))), "Bearer "))
		principal, ok := config.resolve(token)
		if !ok {
			c.AbortWithStatusJSON(consts.StatusUnauthorized, responseEnvelope{
				Message: "访问口令无效或已失效，请重新填写后再试。",
			})
			return
		}

		selectedScopeID := strings.TrimSpace(string(c.GetHeader(scopeHeaderName)))
		accessPrincipal := principal.toAccessPrincipal(selectedScopeID)
		if selectedScopeID != "" && !accessPrincipal.CanAccessScope(selectedScopeID) {
			c.AbortWithStatusJSON(consts.StatusForbidden, responseEnvelope{
				Message: "当前口令不能访问你选择的业务范围。",
			})
			return
		}

		if requirement == authRequirementAdmin && !accessPrincipal.CanAccessAdmin() {
			c.AbortWithStatusJSON(consts.StatusForbidden, responseEnvelope{
				Message: "当前口令没有后台管理权限。",
			})
			return
		}

		c.Next(withPrincipal(ctx, accessPrincipal))
	}
}

func adminAuthMiddleware(config AuthConfig) app.HandlerFunc {
	return authMiddleware(config, authRequirementAdmin)
}

func reviewAuthMiddleware(config AuthConfig) app.HandlerFunc {
	return authMiddleware(config, authRequirementReview)
}

func currentAccessPrincipal(ctx context.Context) domain.AccessPrincipal {
	if principal, ok := accessPrincipalFromContext(ctx); ok {
		return principal
	}
	return demoPrincipal("")
}

func withPrincipal(ctx context.Context, principal domain.AccessPrincipal) context.Context {
	return context.WithValue(ctx, accessPrincipalContextKey, principal)
}

func accessPrincipalFromContext(ctx context.Context) (domain.AccessPrincipal, bool) {
	if ctx == nil {
		return domain.AccessPrincipal{}, false
	}
	principal, ok := ctx.Value(accessPrincipalContextKey).(domain.AccessPrincipal)
	return principal, ok
}

func (c AuthConfig) enabled() bool {
	return len(c.Principals) > 0
}

func (c AuthConfig) resolve(token string) (AuthPrincipal, bool) {
	for _, principal := range c.Principals {
		if strings.TrimSpace(principal.Token) == token && token != "" {
			return principal, true
		}
	}
	return AuthPrincipal{}, false
}

func (p AuthPrincipal) toAccessPrincipal(selectedScopeID string) domain.AccessPrincipal {
	name := strings.TrimSpace(p.DisplayName)
	if name == "" {
		name = "已认证用户"
	}
	return domain.AccessPrincipal{
		PrincipalID:     strings.TrimSpace(p.PrincipalID),
		DisplayName:     name,
		Role:            domain.NormalizeAuthRole(string(p.Role)),
		ScopeIDs:        append([]string(nil), p.ScopeIDs...),
		SelectedScopeID: strings.TrimSpace(selectedScopeID),
	}
}

func demoPrincipal(selectedScopeID string) domain.AccessPrincipal {
	return domain.AccessPrincipal{
		PrincipalID:     "local-demo",
		DisplayName:     "本地演示",
		Role:            domain.AuthRoleAdmin,
		SelectedScopeID: strings.TrimSpace(selectedScopeID),
	}
}
