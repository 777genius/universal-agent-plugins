//go:build !linux && !darwin && !windows

package atomicfile

import (
	"fmt"
	"os"
)

func moveVerifiedFileExclusive(_ *os.File, _ string, _ *os.File, _ *os.File, _ string) error {
	return fmt.Errorf("exclusive file move is unsupported on this platform")
}
