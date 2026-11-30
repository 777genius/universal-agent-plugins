package app

import (
	"archive/tar"
	"bytes"
	"fmt"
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
	// Even a successful identity check must not authorize a later deletion
	// by name: another process may rebind it immediately afterwards.
	if err := stage.verify(); err != nil {
		t.Fatal(err)
	}
	// Simulate substitution after the creation-to-extraction handoff.
	root, err := stage.openExtractionRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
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
	if root, err := stage.openExtractionRoot(); err == nil {
		_ = root.Close()
		t.Fatal("substituted stage admitted for extraction")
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

func TestBundleReplacementWorkspaceCleanupRetainsUnpublishedStage(t *testing.T) {
	stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(false) })
	payload := filepath.Join(stage.path, "payload")
	if err := os.WriteFile(payload, []byte("owned"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := stage.verify(); err != nil {
		t.Fatal(err)
	}
	if err := stage.close(true); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%q", stage.path)) {
		t.Fatalf("retained workspace must be reported, got %v", err)
	}
	body, err := os.ReadFile(payload)
	if err != nil || string(body) != "owned" {
		t.Fatalf("unpublished stage changed: %q %v", body, err)
	}
}

func TestBundleReplacementWorkspaceCleanupAllowsAbsentStage(t *testing.T) {
	stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(false) })
	root, err := stage.openExtractionRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(stage.path, stage.dest); err != nil {
		t.Fatal(err)
	}
	if err := stage.close(true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stage.dest); err != nil {
		t.Fatalf("published directory lost: %v", err)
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

func TestBundleReplacementWorkspaceExtractionRefusesForeignSymlink(t *testing.T) {
	parent := t.TempDir()
	stage, err := prepareBundleInstallWorkspace(filepath.Join(parent, "installed"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stage.close(true) })
	foreign := filepath.Join(parent, "foreign")
	if err := os.Mkdir(foreign, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, filepath.Join(stage.path, "bin")); err != nil {
		t.Skipf("directory symlink unavailable: %v", err)
	}
	root, err := stage.openExtractionRoot()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	body := []byte("new")
	if err := writer.WriteHeader(&tar.Header{Name: "bin/new", Typeflag: tar.TypeReg, Mode: 0o600, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := extractBundleArchive(tar.NewReader(&buffer), root); err == nil {
		t.Fatal("archive extraction escaped the held stage")
	}
	if _, err := os.Lstat(filepath.Join(foreign, "new")); !os.IsNotExist(err) {
		t.Fatalf("foreign directory changed: %v", err)
	}
}

func TestBundleReplacementReturnsCanonicalInstallPath(t *testing.T) {
	parent := t.TempDir()
	actual := filepath.Join(parent, "actual")
	alias := filepath.Join(parent, "alias")
	if err := os.Mkdir(actual, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(actual, alias); err != nil {
		t.Skipf("directory symlink unavailable: %v", err)
	}
	archive := filepath.Join(parent, "bundle.tar.gz")
	writeBundleArchive(t, archive, exportMetadata{}, map[string]bundleEntry{
		"payload": {mode: 0o644, body: []byte("verified")},
	})
	installed, err := installBundleArchive(archive, filepath.Join(alias, "installed"), false)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := filepath.EvalSymlinks(actual)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(canonical, "installed"); installed != want {
		t.Fatalf("returned path %q, want published path %q", installed, want)
	}
	body, err := os.ReadFile(filepath.Join(installed, "payload"))
	if err != nil || string(body) != "verified" {
		t.Fatalf("published payload: %q %v", body, err)
	}
}

func TestBundleReplacementRejectsSubstitutedSealedStage(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "fresh"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			stage, err := prepareBundleInstallWorkspace(filepath.Join(t.TempDir(), "installed"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = stage.close(false) })
			if replace {
				if err := os.Mkdir(stage.dest, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(stage.dest, "plugin"), []byte("old"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(stage.path, "plugin"), []byte("new"), 0o600); err != nil {
				t.Fatal(err)
			}
			proof, err := stage.sealPublication()
			if err != nil {
				t.Fatal(err)
			}
			displaced := stage.path + ".original"
			if err := os.Rename(stage.path, displaced); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(stage.path, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(stage.path, "plugin"), []byte("foreign"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := replacePreparedBundle(stage.root, stage.path, stage.dest, replace, proof, nil); err == nil {
				t.Fatal("substituted sealed stage published")
			}
			requireBundleTransactionBody(t, displaced, "new")
			requireBundleTransactionBody(t, stage.path, "foreign")
			if replace {
				requireBundleTransactionBody(t, stage.dest, "old")
			} else if _, err := os.Lstat(stage.dest); !os.IsNotExist(err) {
				t.Fatalf("unexpected destination: %v", err)
			}
		})
	}
}
