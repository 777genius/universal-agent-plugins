//go:build !windows && !darwin && !(linux && (amd64 || arm64))

package dirswap

import (
	"fmt"
	"os"
)

func openPreparedDirectoryHandles(path string, parent *os.File, stagedInfo os.FileInfo) (*os.File, *os.File, error) {
	return nil, nil, fmt.Errorf("prepared directory custody is unsupported on this platform")
}
