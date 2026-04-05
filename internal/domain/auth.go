package domain

import "strings"

type AuthRole string

const (
	AuthRoleSubmitter AuthRole = "submitter"
	AuthRoleReviewer  AuthRole = "reviewer"
	AuthRoleAdmin     AuthRole = "admin"
)

type AccessPrincipal struct {
	PrincipalID     string   `json:"principal_id"`
	DisplayName     string   `json:"display_name"`
	Role            AuthRole `json:"role"`
	ScopeIDs        []string `json:"scope_ids,omitempty"`
	SelectedScopeID string   `json:"selected_scope_id,omitempty"`
}

func NormalizeAuthRole(value string) AuthRole {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case string(AuthRoleSubmitter):
		return AuthRoleSubmitter
	case string(AuthRoleReviewer):
		return AuthRoleReviewer
	case string(AuthRoleAdmin):
		return AuthRoleAdmin
	default:
		return AuthRole("")
	}
}

func (p AccessPrincipal) CanAccessAdmin() bool {
	return p.Role == AuthRoleAdmin
}

func (p AccessPrincipal) CanResumeReview() bool {
	return p.Role == AuthRoleReviewer || p.Role == AuthRoleAdmin
}

func (p AccessPrincipal) IsGlobal() bool {
	if len(p.ScopeIDs) == 0 {
		return true
	}
	for _, scopeID := range p.ScopeIDs {
		if strings.TrimSpace(scopeID) == "*" {
			return true
		}
	}
	return false
}

func (p AccessPrincipal) AllowedScopeIDs() []string {
	if p.IsGlobal() {
		return nil
	}

	result := make([]string, 0, len(p.ScopeIDs))
	for _, scopeID := range p.ScopeIDs {
		trimmed := strings.TrimSpace(scopeID)
		if trimmed == "" {
			continue
		}
		result = append(result, trimmed)
	}
	return result
}

func (p AccessPrincipal) DefaultScopeID() string {
	if strings.TrimSpace(p.SelectedScopeID) != "" {
		return strings.TrimSpace(p.SelectedScopeID)
	}
	if len(p.ScopeIDs) == 1 {
		return strings.TrimSpace(p.ScopeIDs[0])
	}
	return ""
}

func (p AccessPrincipal) CanAccessScope(scopeID string) bool {
	trimmed := strings.TrimSpace(scopeID)
	if trimmed == "" {
		return p.IsGlobal()
	}
	if p.IsGlobal() {
		return true
	}
	for _, allowed := range p.ScopeIDs {
		if strings.TrimSpace(allowed) == trimmed {
			return true
		}
	}
	return false
}
