package http

import (
	"context"
	stdhttp "net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestAdminAuthMiddlewareAllowsWhenTokenUnset(t *testing.T) {
	engine := newAuthTestEngine(adminAuthMiddleware(AuthConfig{}))

	response := performRequest(t, engine, stdhttp.MethodGet, "/v1/admin/overview", "")
	if response.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode())
	}
}

func TestAdminAuthMiddlewareRejectsMissingToken(t *testing.T) {
	engine := newAuthTestEngine(adminAuthMiddleware(testAuthConfig("secret", domain.AuthRoleAdmin)))

	response := performRequest(t, engine, stdhttp.MethodGet, "/v1/admin/overview", "")
	if response.StatusCode() != stdhttp.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", response.StatusCode())
	}
}

func TestAdminAuthMiddlewareAcceptsValidToken(t *testing.T) {
	engine := newAuthTestEngine(adminAuthMiddleware(testAuthConfig("secret", domain.AuthRoleAdmin)))

	response := performRequest(t, engine, stdhttp.MethodGet, "/v1/admin/overview", "", ut.Header{
		Key:   "Authorization",
		Value: "Bearer secret",
	})
	if response.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode())
	}
}

func TestReviewAuthMiddlewareRejectsMissingToken(t *testing.T) {
	engine := newReviewAuthTestEngine(reviewAuthMiddleware(testAuthConfig("secret", domain.AuthRoleSubmitter)))

	response := performRequest(t, engine, stdhttp.MethodGet, "/v1/reviews", "")
	if response.StatusCode() != stdhttp.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", response.StatusCode())
	}
}

func TestReviewAuthMiddlewareAcceptsValidToken(t *testing.T) {
	engine := newReviewAuthTestEngine(reviewAuthMiddleware(testAuthConfig("secret", domain.AuthRoleSubmitter)))

	response := performRequest(t, engine, stdhttp.MethodGet, "/v1/reviews", "", ut.Header{
		Key:   "Authorization",
		Value: "Bearer secret",
	})
	if response.StatusCode() != stdhttp.StatusOK {
		t.Fatalf("expected status 200, got %d", response.StatusCode())
	}
}

func testAuthConfig(token string, role domain.AuthRole, scopeIDs ...string) AuthConfig {
	return AuthConfig{
		Principals: []AuthPrincipal{
			{
				PrincipalID: "principal_001",
				DisplayName: "测试账号",
				Token:       token,
				Role:        role,
				ScopeIDs:    append([]string(nil), scopeIDs...),
			},
		},
	}
}

func newAuthTestEngine(middleware app.HandlerFunc) *server.Hertz {
	engine := server.New(
		server.WithDisablePrintRoute(true),
		server.WithRedirectTrailingSlash(false),
	)
	group := engine.Group("/v1/admin", middleware)
	group.GET("/overview", func(_ context.Context, c *app.RequestContext) {
		c.SetStatusCode(stdhttp.StatusOK)
	})
	return engine
}

func newReviewAuthTestEngine(middleware app.HandlerFunc) *server.Hertz {
	engine := server.New(
		server.WithDisablePrintRoute(true),
		server.WithRedirectTrailingSlash(false),
	)
	group := engine.Group("/v1/reviews", middleware)
	group.GET("", func(_ context.Context, c *app.RequestContext) {
		c.SetStatusCode(stdhttp.StatusOK)
	})
	return engine
}
