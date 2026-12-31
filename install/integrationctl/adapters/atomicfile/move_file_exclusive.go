package atomicfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MoveVerifiedFileExclusive moves a single regular file between retained
// directories without replacing the destination. expected is the caller's
// original open file, not a later observation of the source name. A failure
// after the syscall may leave the move visible; callers must reconcile against
// their own original identities and retain any unexpected object. This does
// not provide writer authorization, a journal, or directory-entry durability.
func MoveVerifiedFileExclusive(from *os.File, old string, expected *os.File, to *os.File, newName string) error {
	if from == nil || expected == nil || to == nil || !exclusiveLeaf(old) || !exclusiveLeaf(newName) {
		return fmt.Errorf("exclusive file move requires retained directories and single component names")
	}
	for _, directory := range []*os.File{from, to} {
		info, err := directory.Stat()
		if err != nil || !info.IsDir() {
			return fmt.Errorf("exclusive file move requires ordinary directory handles")
		}
	}
	info, err := expected.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("exclusive file move requires an original regular file")
	}
	return moveVerifiedFileExclusive(from, old, expected, to, newName)
}

func exclusiveLeaf(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name &&
		!strings.ContainsAny(name, "/\\:\x00") && filepath.IsLocal(name)
}
