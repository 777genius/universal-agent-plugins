package clients

import "github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"

// NativeProjectionRefreshObserver detects an obsolete installed layout without
// writing or executing package content. A true result only requests ordinary
// update preparation; it grants no ownership and bypasses no integrity checks.
type NativeProjectionRefreshObserver interface {
	RequiresProjectionRefresh(scope domain.InstallScope, targetPath string) bool
}
