//go:build windows

package managedpolicy

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// fileOwner is not used on Windows, where clients document no owner rule.
func fileOwner(fs.FileInfo) (uint32, bool) { return 0, false }

// machineRegistryKey reports whether a key under HKLM exists, read through
// the 64-bit view that machine policy is written to. It only opens the key.
func machineRegistryKey(path string) (bool, error) {
	root, subkey, ok := strings.Cut(path, `\`)
	if !ok || root != "HKLM" {
		return false, fmt.Errorf("unsupported registry location %q", path)
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, subkey, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, key.Close()
}
