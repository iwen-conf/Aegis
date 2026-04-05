package app

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	httptransport "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/transport/http"
)

type persistedAuthConfig struct {
	Principals []persistedAuthPrincipal `json:"principals"`
}

type persistedAuthPrincipal struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Token    string   `json:"token"`
	Role     string   `json:"role"`
	ScopeIDs []string `json:"scope_ids"`
}

func buildAuthConfig(cfg Config) (httptransport.AuthConfig, error) {
	config, err := readAuthConfigFile(cfg.AuthConfigFile)
	if err != nil {
		return httptransport.AuthConfig{}, err
	}
	if len(config.Principals) > 0 {
		return config, nil
	}

	if strings.TrimSpace(cfg.BearerToken) == "" {
		if cfg.AuthDisabled {
			return httptransport.AuthConfig{}, nil
		}
		return httptransport.AuthConfig{}, errors.New("访问保护尚未配置。请设置 AEGIS_BEARER_TOKEN 或提供包含账号的 AEGIS_AUTH_CONFIG_FILE；如仅用于本地演示，请显式设置 AEGIS_AUTH_DISABLED=true。")
	}

	return httptransport.AuthConfig{
		Principals: []httptransport.AuthPrincipal{
			{
				PrincipalID: "legacy-admin",
				DisplayName: "默认管理员",
				Token:       strings.TrimSpace(cfg.BearerToken),
				Role:        domain.AuthRoleAdmin,
			},
		},
	}, nil
}

func readAuthConfigFile(path string) (httptransport.AuthConfig, error) {
	if strings.TrimSpace(path) == "" {
		return httptransport.AuthConfig{}, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return httptransport.AuthConfig{}, nil
		}
		return httptransport.AuthConfig{}, err
	}

	var persisted persistedAuthConfig
	if err := json.Unmarshal(content, &persisted); err != nil {
		return httptransport.AuthConfig{}, err
	}

	config := httptransport.AuthConfig{
		Principals: make([]httptransport.AuthPrincipal, 0, len(persisted.Principals)),
	}
	for _, item := range persisted.Principals {
		role := domain.NormalizeAuthRole(item.Role)
		if role == "" {
			return httptransport.AuthConfig{}, errors.New("访问权限配置中存在无效角色，请检查 auth 配置文件。")
		}
		token := strings.TrimSpace(item.Token)
		if token == "" {
			return httptransport.AuthConfig{}, errors.New("访问权限配置中存在空口令，请检查 auth 配置文件。")
		}
		config.Principals = append(config.Principals, httptransport.AuthPrincipal{
			PrincipalID: strings.TrimSpace(item.ID),
			DisplayName: strings.TrimSpace(item.Name),
			Token:       token,
			Role:        role,
			ScopeIDs:    append([]string(nil), item.ScopeIDs...),
		})
	}

	return config, nil
}
