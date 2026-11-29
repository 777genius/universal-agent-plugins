package app

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/adapters/atomicfile"
)

// Files are flushed during extraction. Flush directory entries bottom-up
// before the transaction is allowed to remove an old bundle.
func syncBundleDirectories(root string) error {
	var dirs []string
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	}); err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := atomicfile.SyncDirectory(dirs[i]); err != nil {
			return fmt.Errorf("sync bundle staging directory: %w", err)
		}
	}
	return atomicfile.SyncDirectory(filepath.Dir(root))
}
