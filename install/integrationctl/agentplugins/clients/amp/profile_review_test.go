package amp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExplicitProfilePreservesCallerSelectedRoot(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	root := filepath.Join(home, ".config", "amp")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	for _, selected := range []string{root, filepath.Join(home, "elsewhere")} {
		got, err := New().ResolveProfileRoot(selected)
		if err != nil || got != selected {
			t.Fatalf("caller-selected profile: %q %v", got, err)
		}
	}
	alias := filepath.Join(home, "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if got, err := New().ResolveProfileRoot(alias); err != nil || got != root {
		t.Fatalf("native alias: %q %v", got, err)
	}
}
