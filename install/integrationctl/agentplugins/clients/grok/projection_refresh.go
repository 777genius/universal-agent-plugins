package grok

import (
	"os"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

var _ clients.NativeProjectionRefreshObserver = (*Adapter)(nil)

func (*Adapter) RequiresProjectionRefresh(scope domain.InstallScope, targetPath string) bool {
	if scope != domain.ScopeUser || !filepath.IsAbs(targetPath) {
		return false
	}
	_, err := os.Lstat(filepath.Join(targetPath, "plugin.json"))
	return err == nil
}
