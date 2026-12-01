//go:build !windows && !darwin && !(linux && (amd64 || arm64))

package dirswap

import "fmt"

func renamePreparedDirectory(proof PreparedPublication, stagingPath, activePath string) error {
	return fmt.Errorf("prepared directory custody publication is unsupported on this platform")
}
