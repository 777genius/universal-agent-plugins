//go:build !linux && !darwin

package filesystem

import (
	"fmt"
	"os"
)

// Do not substitute mode-bit checks for Windows ACL and retained-handle
// authority. The transaction owner is not admitted on unqualified platforms.
func validateArtifactPrivateDirectory(*heldArtifactProject) error {
	return fmt.Errorf("private artifact state authority is not qualified on this platform")
}

func validateArtifactPrivateFile(*os.File) error {
	return fmt.Errorf("private artifact state authority is not qualified on this platform")
}

func validateArtifactCleanupDirectory(os.FileInfo) error {
	return fmt.Errorf("artifact cleanup authority is not qualified on this platform")
}
