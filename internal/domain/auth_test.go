package domain

import "testing"

func TestAccessPrincipalRoleAndScopeHelpers(t *testing.T) {
	principal := AccessPrincipal{
		Role:            AuthRoleReviewer,
		ScopeIDs:        []string{"north", "south"},
		SelectedScopeID: "south",
	}

	if NormalizeAuthRole("ADMIN") != AuthRoleAdmin {
		t.Fatal("expected auth role normalization")
	}
	if principal.CanAccessAdmin() {
		t.Fatal("reviewer should not have admin access")
	}
	if !principal.CanResumeReview() {
		t.Fatal("reviewer should be allowed to resume review")
	}
	if principal.IsGlobal() {
		t.Fatal("scoped principal should not be global")
	}
	if principal.DefaultScopeID() != "south" {
		t.Fatalf("expected selected scope south, got %q", principal.DefaultScopeID())
	}
	if !principal.CanAccessScope("north") || principal.CanAccessScope("west") {
		t.Fatal("unexpected scope access result")
	}

	global := AccessPrincipal{
		Role:     AuthRoleAdmin,
		ScopeIDs: []string{"*"},
	}
	if !global.IsGlobal() {
		t.Fatal("admin wildcard principal should be global")
	}
	if global.AllowedScopeIDs() != nil {
		t.Fatalf("expected nil allowed scopes for global principal, got %#v", global.AllowedScopeIDs())
	}
}
