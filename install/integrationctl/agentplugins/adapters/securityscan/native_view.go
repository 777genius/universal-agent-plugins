package securityscan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/filetree"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const nativeViewScheme = "agentplugins-native-view/v1"

// nativeView lets the pinned scanner assess a native .codex-plugin package.
// lintai's agent-plugin scan requires a root Agent Plugins plugin.json, so the
// view is a private copy of the package with a synthesized one that only names
// the package. lintai still reads the package's own skills, .mcp.json and
// instruction files; it does not assess .app.json or .codex-plugin/plugin.json.
// The signed index describes standard packages, so it never answers for a view.
type nativeView struct {
	manifest []byte
	digest   string
}

func newNativeView(pluginName string, commands map[string]domain.Command) (*nativeView, error) {
	if strings.TrimSpace(pluginName) == "" {
		return nil, errors.New("native package security scan requires the package name")
	}
	// The native importer never produces commands; refuse rather than scan a
	// package that is not what a client would receive.
	if len(commands) != 0 {
		return nil, errors.New("native package security scan does not support commands")
	}
	manifest, err := json.Marshal(struct {
		Schema string `json:"$schema"`
		Name   string `json:"name"`
	}{Schema: domain.PluginSchemaV1, Name: pluginName})
	if err != nil {
		return nil, fmt.Errorf("render native package scan manifest: %w", err)
	}
	digest := sha256.Sum256([]byte(nativeViewScheme + "\x00" + string(manifest)))
	return &nativeView{manifest: manifest, digest: "sha256:" + hex.EncodeToString(digest[:])}, nil
}

// cacheKey keeps a native verdict apart from any bare-package verdict and from
// one produced by a different synthesized manifest.
func (view *nativeView) cacheKey(base string) string {
	return viewCacheKey(base, view.digest)
}

// materialize copies the snapshot into a private directory and adds the
// synthesized manifest. A snapshot that already has a root plugin.json is not
// a native package and is refused. The caller removes the returned directory.
func (view *nativeView) materialize(snapshotRoot string) (string, string, error) {
	return materializeView(snapshotRoot, "agentplugins-native-view-*", "native package scan view", view.write)
}

func (view *nativeView) write(snapshotRoot, root string) error {
	if err := filetree.CopyDir(snapshotRoot, root); err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(root, "plugin.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(view.manifest); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
