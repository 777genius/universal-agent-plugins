//go:build !windows

package managedpolicy

import (
	"io/fs"
	"syscall"
)

// fileOwner returns the user that owns a file.
func fileOwner(info fs.FileInfo) (uint32, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return stat.Uid, true
}

// machineRegistryKey finds no registry outside Windows.
func machineRegistryKey(string) (bool, error) { return false, nil }
