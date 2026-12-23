package cmd

import (
	sdkAuth "github.com/router-for-me/CLIProxyAPI/v8/sdk/auth"
)

// newAuthManager creates a new authentication manager instance with all supported
<<<<<<< HEAD
// authenticators and a file-based token store. It initializes authenticators for
// Codex, Claude, Antigravity, Kimi, xAI, Devin, and Meta providers.
||||||| fde40c5a0
// authenticators and a file-based token store. It initializes authenticators for
// Codex, Claude, Antigravity, Kimi, and xAI providers.
=======
// authenticators and a file-based token store.
>>>>>>> sync
//
// Returns:
//   - *sdkAuth.Manager: A configured authentication manager instance
func newAuthManager() *sdkAuth.Manager {
	store := sdkAuth.GetTokenStore()
	manager := sdkAuth.NewManager(store,
		sdkAuth.NewCodexAuthenticator(),
		sdkAuth.NewClaudeAuthenticator(),
		sdkAuth.NewAntigravityAuthenticator(),
		sdkAuth.NewKimiAuthenticator(),
<<<<<<< HEAD
		sdkAuth.NewKimiAIAuthenticator(),
		sdkAuth.NewKimiAIDotAuthenticator(),
		sdkAuth.NewXAIAuthenticator(),
		sdkAuth.CopilotAuthenticator{},
		sdkAuth.NewDevinAuthenticator(),
		sdkAuth.NewMetaAuthenticator(),
		sdkAuth.NewGoogleUltraAuthenticator(),
||||||| fde40c5a0
		sdkAuth.NewXAIAuthenticator(),
=======
		sdkAuth.NewKiroAuthenticator(),
		sdkAuth.NewGitHubCopilotAuthenticator(),
		sdkAuth.NewKiloAuthenticator(),
		sdkAuth.NewGitLabAuthenticator(),
		sdkAuth.NewCodeBuddyAuthenticator(),
		sdkAuth.NewCursorAuthenticator(),
>>>>>>> sync
	)
	return manager
}
