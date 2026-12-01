//go:build !windows

package fs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

func TestPublishFileAtomicPostCommitIdentityFailure(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "exclusive"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			dest := filepath.Join(dir, "plugin")
			if replace {
				if err := os.WriteFile(dest, []byte("old"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			stage, err := createStagedFile(dir)
			if err != nil {
				t.Fatal(err)
			}
			verify := stage.verifyDestinationFunc
			stage.verifyDestinationFunc = func(name string) error {
				got, err := os.ReadFile(dest)
				if err != nil || string(got) != "new" {
					return errors.New("publication did not occur before verification")
				}
				next := filepath.Join(dir, "next")
				if err := os.WriteFile(next, []byte("other"), 0o700); err != nil {
					return err
				}
				if err := os.Rename(next, dest); err != nil {
					return err
				}
				return verify(name)
			}
			err = publishStagedFile(context.Background(), stage, dir, "plugin", strings.NewReader("new"), 3, 0o755, replace)
			var committed *domain.CommittedPublicationError
			if !errors.As(err, &committed) || committed.RequestedPath != dest || committed.Destination != "" ||
				!strings.Contains(err.Error(), "published destination identity changed") {
				t.Fatalf("expected committed but unverified outcome, got %v", err)
			}
			got, err := os.ReadFile(dest)
			if err != nil || string(got) != "other" {
				t.Fatalf("competing destination changed: %q %v", got, err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Fatalf("staging residue: %v %v", entries, err)
			}
		})
	}
}

func TestPublishFileAtomicPostCommitRequestedAliasRebind(t *testing.T) {
	root := t.TempDir()
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	canonicalFirst, err := filepath.EvalSymlinks(first)
	if err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "requested")
	if err := os.Symlink(first, alias); err != nil {
		t.Fatal(err)
	}
	stage, err := createStagedFile(alias)
	if err != nil {
		t.Fatal(err)
	}
	verify := stage.verifyDestinationFunc
	stage.verifyDestinationFunc = func(name string) error {
		if err := verify(name); err != nil {
			return err
		}
		if err := os.Remove(alias); err != nil {
			return err
		}
		return os.Symlink(second, alias)
	}
	err = publishStagedFile(context.Background(), stage, alias, "plugin", strings.NewReader("new"), 3, 0o755, false)
	var committed *domain.CommittedPublicationError
	if !errors.As(err, &committed) || committed.RequestedPath != filepath.Join(alias, "plugin") ||
		committed.Destination != filepath.Join(canonicalFirst, "plugin") || !strings.Contains(err.Error(), "requested install directory identity changed") {
		t.Fatalf("expected committed but unverified alias, got %v", err)
	}
	got, err := os.ReadFile(filepath.Join(first, "plugin"))
	if err != nil || string(got) != "new" {
		t.Fatalf("committed bytes: %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(second, "plugin")); !os.IsNotExist(err) {
		t.Fatalf("rebound directory changed: %v", err)
	}
}
