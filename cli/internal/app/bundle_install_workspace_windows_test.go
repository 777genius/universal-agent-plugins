//go:build windows

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundleReplacementWindowsStageCreationUsesHeldRoot(t *testing.T) {
	parent := t.TempDir()
	other := t.TempDir()
	root, err := os.OpenRoot(parent)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	const name = ".plugin-kit-ai-bundle-stage"
	displayPath := filepath.Join(other, name)
	if err := createBundleStageDirectory(root, name, displayPath); err != nil {
		t.Fatal(err)
	}
	info, err := root.Stat(name)
	if err != nil || !info.IsDir() {
		t.Fatalf("stage missing from held root: %v", err)
	}
	if _, err := os.Lstat(displayPath); !os.IsNotExist(err) {
		t.Fatalf("unrelated display path was created: %v", err)
	}
	if err := createBundleStageDirectory(root, name, displayPath); err == nil {
		t.Fatal("existing stage was accepted")
	}
}
