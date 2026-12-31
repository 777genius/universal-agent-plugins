//go:build !linux && !darwin

package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestArtifactStateOwnerUnqualifiedPlatformRefuses(t *testing.T) {
	root, state := t.TempDir(), t.TempDir()
	owner, err := openArtifactStateOwner(t.Context(), root, state)
	if owner != nil {
		_ = owner.close()
	}
	if err == nil || owner != nil {
		t.Fatal("unqualified platform obtained write authority")
	}
	if _, err := os.Lstat(filepath.Join(state, "mutation.lock")); !os.IsNotExist(err) {
		t.Fatalf("refusal created mutation lock: %v", err)
	}
}
