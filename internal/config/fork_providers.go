package config

import (
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/constant"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

func (cfg *Config) DedicatedProviderConfigs() []registry.ProviderConfig {
	out := make([]registry.ProviderConfig, 0, len(cfg.OpenAICompatibility))
	for _, c := range cfg.OpenAICompatibility {
		if c.Disabled || c.Name == "" {
			continue
		}
		baseURL := c.BaseURL
		if baseURL == "" {
			baseURL = defaultProviderBaseURL(c.Name)
		}
		if baseURL == "" {
			// No base URL and no known default: cannot reach a models endpoint.
			continue
		}
		pc := registry.ProviderConfig{
			Name:       c.Name,
			BaseURL:    baseURL,
			ModelsPath: defaultProviderModelsPath(c.Name),
			ParseStyle: defaultProviderParseStyle(c.Name),
		}
		if c.ModelsPath != "" {
			pc.ModelsPath = c.ModelsPath
		}
		if c.ParseStyle != "" {
			pc.ParseStyle = registry.ProviderParseStyle(c.ParseStyle)
		}
		if len(c.APIKeyEntries) > 0 {
			pc.APIKey = c.APIKeyEntries[0].APIKey
		}
		for _, m := range c.Models {
			clientID := m.Alias
			if clientID == "" {
				clientID = m.Name
			}
			if clientID == "" {
				continue
			}
			pc.ConfiguredModels = append(pc.ConfiguredModels, registry.ConfiguredModel{
				ClientID:     clientID,
				UpstreamName: m.Name,
			})
		}
		out = append(out, pc)
	}
	return out
}

func defaultProviderBaseURL(name string) string {
	switch strings.ToLower(name) {
	case constant.OpenCode:
		return "https://opencode.ai"
	case constant.OpenCodeGo:
		return "https://opencode.ai"
	case constant.OpenRouter:
		return "https://openrouter.ai/api/v1"
	case constant.ZAi:
		return "https://api.z.ai/v1"
	default:
		return ""
	}
}

func defaultProviderModelsPath(name string) string {
	switch strings.ToLower(name) {
	// OpenCode Go (mimo) and OpenCode (Zen) use distinct endpoints:
	//   go  -> https://opencode.ai/zen/go/v1/models
	//   zen -> https://opencode.ai/zen/v1/models
	case constant.OpenCodeGo:
		return "/zen/go/v1/models"
	case constant.OpenCode:
		return "/zen/v1/models"
	case constant.OpenRouter, constant.ZAi:
		return "/models"
	default:
		// Documented base URLs already include /v1 (e.g. openrouter
		// "https://openrouter.ai/api/v1"), so the suffix is just "/models".
		// Returning "/v1/models" here would double the /v1 segment.
		return "/models"
	}
}

func defaultProviderParseStyle(name string) registry.ProviderParseStyle {
	switch strings.ToLower(name) {
	case constant.OpenCode, constant.OpenCodeGo:
		return registry.ParseStyleOpenCode
	default:
		return registry.ParseStyleTopLevel
	}
}
