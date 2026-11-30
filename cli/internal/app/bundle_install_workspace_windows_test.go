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
	created, err := createBundleStageDirectory(root, name, displayPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = created.Close() })
	identity, err := created.Stat()
	if err != nil {
		t.Fatal(err)
	}
	info, err := bundleRootIdentity(root, name)
	if err != nil || !info.IsDir() || !os.SameFile(identity, info) {
		t.Fatalf("stage missing from held root: %v", err)
	}
	if _, err := os.Lstat(displayPath); !os.IsNotExist(err) {
		t.Fatalf("unrelated display path was created: %v", err)
	}
	if duplicate, err := createBundleStageDirectory(root, name, displayPath); err == nil {
		_ = duplicate.Close()
		t.Fatal("existing stage was accepted")
	}
}

func TestBundleReplacementWindowsStageCustodyThroughExtractionHandoff(t *testing.T) {
	stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(false) })
	moved := stage.path + ".moved"
	if err := os.Rename(stage.path, moved); err == nil {
		t.Fatal("stage could be replaced after creation and before extraction")
	}
	root, err := stage.openExtractionRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, moved); err == nil {
		_ = root.Close()
		t.Fatal("stage could be replaced while extraction root was held")
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, moved); err == nil {
		t.Fatal("creation custody was released before sealing")
	}
	proof, err := stage.sealPublication()
	if err != nil {
		t.Fatal(err)
	}
	if err := proof.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, moved); err != nil {
		t.Fatalf("creation custody leaked after sealing: %v", err)
	}
	if err := os.Mkdir(stage.path, 0o700); err != nil {
		t.Fatal(err)
	}
	if foreign, err := stage.openExtractionRoot(); err == nil {
		_ = foreign.Close()
		t.Fatal("foreign replacement was admitted after extraction")
	}
}
