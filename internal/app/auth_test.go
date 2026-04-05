package app

import (
	"os"
	"path/filepath"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestBuildAuthConfigUsesLegacyBearerFallback(t *testing.T) {
	config, err := buildAuthConfig(Config{
		BearerToken: "legacy-secret",
	})
	if err != nil {
		t.Fatalf("buildAuthConfig returned error: %v", err)
	}
	if len(config.Principals) != 1 {
		t.Fatalf("expected one fallback principal, got %d", len(config.Principals))
	}
	if config.Principals[0].Role != domain.AuthRoleAdmin {
		t.Fatalf("expected admin fallback role, got %s", config.Principals[0].Role)
	}
}

func TestBuildAuthConfigRequiresExplicitDemoModeWhenProtectionMissing(t *testing.T) {
	if _, err := buildAuthConfig(Config{}); err == nil {
		t.Fatal("expected missing auth protection to fail without explicit demo mode")
	}
}

func TestBuildAuthConfigAllowsExplicitDemoMode(t *testing.T) {
	config, err := buildAuthConfig(Config{
		AuthDisabled: true,
	})
	if err != nil {
		t.Fatalf("buildAuthConfig returned error: %v", err)
	}
	if len(config.Principals) != 0 {
		t.Fatalf("expected explicit demo mode to return no principals, got %d", len(config.Principals))
	}
}

func TestBuildAuthConfigLoadsScopedPrincipalsFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(path, []byte(`{
		"principals":[
			{"id":"north-reviewer","name":"北区复核","token":"secret-1","role":"reviewer","scope_ids":["north"]},
			{"id":"admin","name":"管理员","token":"secret-2","role":"admin","scope_ids":["*"]}
		]
	}`), 0o644); err != nil {
		t.Fatalf("failed to write auth file: %v", err)
	}

	config, err := buildAuthConfig(Config{
		AuthConfigFile: path,
	})
	if err != nil {
		t.Fatalf("buildAuthConfig returned error: %v", err)
	}
	if len(config.Principals) != 2 {
		t.Fatalf("expected two principals, got %d", len(config.Principals))
	}
	if config.Principals[0].Role != domain.AuthRoleReviewer {
		t.Fatalf("expected reviewer role, got %s", config.Principals[0].Role)
	}
	if len(config.Principals[0].ScopeIDs) != 1 || config.Principals[0].ScopeIDs[0] != "north" {
		t.Fatalf("expected scoped reviewer, got %#v", config.Principals[0].ScopeIDs)
	}
}
