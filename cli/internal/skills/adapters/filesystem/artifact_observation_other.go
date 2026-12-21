//go:build !linux && !darwin && !windows

package filesystem

import (
	"fmt"
	"os"
)

func artifactLeafIdentity(*os.File) (string, error) {
	return "", fmt.Errorf("physical artifact observation is unsupported on this platform")
}
