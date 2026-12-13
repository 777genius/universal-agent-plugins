//go:build windows

package atomicfile

import "os"

func syncParent(string) error {
	return nil
}

func syncRoot(*os.Root) error { return nil }
