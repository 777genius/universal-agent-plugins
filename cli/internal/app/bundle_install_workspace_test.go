package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundleReplacementWorkspaceCleanupPreservesForeignDirectory(t *testing.T) {
	stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(false) })
	original := stage.path + ".original"
	if err := os.Rename(stage.path, original); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(stage.path, 0o700); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(stage.path, "foreign.txt")
	if err := os.WriteFile(foreign, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := stage.verify(); err == nil {
		t.Fatal("substituted stage admitted for publication")
	}
	if err := stage.close(true); err == nil || !strings.Contains(err.Error(), "preserve workspace") {
		t.Fatalf("expected ownership refusal, got %v", err)
	}
	body, err := os.ReadFile(foreign)
	if err != nil || string(body) != "foreign" {
		t.Fatalf("foreign staging replacement changed: %q %v", body, err)
	}
	if _, err := os.Stat(original); err != nil {
		t.Fatalf("original staging directory lost: %v", err)
	}
}

func TestBundleReplacementWorkspaceCleanupRemovesOnlyOriginal(t *testing.T) {
	stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(false) })
	if err := os.WriteFile(filepath.Join(stage.path, "payload"), []byte("owned"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := stage.verify(); err != nil {
		t.Fatal(err)
	}
	if err := stage.close(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(stage.path); !os.IsNotExist(err) {
		t.Fatalf("original staging not removed: %v", err)
	}
}

func TestBundleReplacementWorkspaceCanonicalizesParentBeforeStaging(t *testing.T) {
	root := t.TempDir()
	actual := filepath.Join(root, "actual")
	other := filepath.Join(root, "other")
	alias := filepath.Join(root, "alias")
	for _, dir := range []string{actual, other} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(actual, alias); err != nil {
		t.Skipf("directory symlink unavailable: %v", err)
	}
	stage, err := prepareBundleInstallWorkspace(filepath.Join(alias, "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(true) })
	canonical, err := filepath.EvalSymlinks(actual)
	if err != nil {
		t.Fatal(err)
	}
	if stage.dest != filepath.Join(canonical, "installed") {
		t.Fatalf("destination is not pinned to original parent: %q", stage.dest)
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, alias); err != nil {
		t.Fatal(err)
	}
	if err := stage.verify(); err != nil {
		t.Fatalf("retargeting the unused alias affected the original stage: %v", err)
	}
}
