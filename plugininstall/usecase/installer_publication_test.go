package usecase

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/777genius/plugin-kit-ai/plugininstall/adapters/fs"
	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
)

type interceptPublisher struct {
	fs.OS
	beforePublish func(string) error
	afterPublish  func(string) error
}

func (publisher interceptPublisher) PublishFileAtomic(ctx context.Context, dir, name string, r io.Reader, size int64, perm uint32, replace bool) error {
	path := filepath.Join(dir, name)
	if publisher.beforePublish != nil {
		if err := publisher.beforePublish(path); err != nil {
			return err
		}
	}
	if err := publisher.OS.PublishFileAtomic(ctx, dir, name, r, size, perm, replace); err != nil {
		return err
	}
	if publisher.afterPublish != nil {
		return publisher.afterPublish(path)
	}
	return nil
}

func publicationTestInstaller(t *testing.T) *Installer {
	t.Helper()
	asset := fmt.Sprintf("plug_1.0.0_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	payload := mustTarGzFixture(t, "plug", []byte("verified-new"))
	return newTestInstaller(&fakeGH{
		rel: &domain.Release{
			TagName: "v1",
			Assets: []domain.Asset{
				{Name: "checksums.txt", BrowserDownloadURL: "https://example.test/c"},
				{Name: asset, BrowserDownloadURL: "https://example.test/a"},
			},
		},
		blobs: map[string][]byte{
			"https://example.test/c": []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256(payload), asset)),
			"https://example.test/a": payload,
		},
	})
}

func TestInstaller_PublicationFailurePreservesOldExecutable(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "plug")
	if err := os.WriteFile(dest, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("injected publication failure")
	inst := publicationTestInstaller(t)
	inst.FS = interceptPublisher{beforePublish: func(path string) error {
		if path != dest {
			t.Fatalf("unexpected path: %s", path)
		}
		return injected
	}}
	_, err := inst.Run(context.Background(), Input{
		Owner: "o", Repo: "r", Tag: "v1", InstallDir: dir, Force: true, Target: testTarget(),
	})
	if !errors.Is(err, injected) {
		t.Fatalf("expected failure at publication, got %v", err)
	}
	body, err := os.ReadFile(dest)
	if err != nil || string(body) != "old" {
		t.Fatalf("old executable lost: %q %v", body, err)
	}
}

func TestInstaller_PublicationRejectsLateCreatorWithoutForce(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "plug")
	inst := publicationTestInstaller(t)
	inst.FS = interceptPublisher{beforePublish: func(path string) error {
		return os.WriteFile(path, []byte("foreign"), 0o600)
	}}
	_, err := inst.Run(context.Background(), Input{
		Owner: "o", Repo: "r", Tag: "v1", InstallDir: dir, Target: testTarget(),
	})
	var failure *domain.Error
	if !errors.As(err, &failure) || failure.Code != domain.ExitFS {
		t.Fatalf("expected exclusive publication conflict, got %v", err)
	}
	body, err := os.ReadFile(dest)
	if err != nil || string(body) != "foreign" {
		t.Fatalf("concurrent creator lost: %q %v", body, err)
	}
}

func TestInstaller_CommittedCleanupRetainsResult(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "plug")
	if err := os.WriteFile(dest, []byte("old"), 0o700); err != nil {
		t.Fatal(err)
	}
	injected := errors.New("cleanup failed after publication")
	inst := publicationTestInstaller(t)
	inst.FS = interceptPublisher{afterPublish: func(path string) error {
		return &domain.CommittedPublicationError{Destination: path, Cause: injected}
	}}
	result, err := inst.Run(context.Background(), Input{
		Owner: "o", Repo: "r", Tag: "v1", InstallDir: dir, OutputName: "plug", Force: true, Target: testTarget(),
	})
	var committed *domain.CommittedPublicationError
	if !errors.As(err, &committed) || !errors.Is(err, injected) {
		t.Fatalf("expected committed outcome, got %v", err)
	}
	if result.ResolvedInstallPath != dest || !result.Overwrote || result.ReleaseRef != "v1" {
		t.Fatalf("committed result discarded: %+v", result)
	}
	body, err := os.ReadFile(dest)
	if err != nil || string(body) != "verified-new" {
		t.Fatalf("committed executable: %q %v", body, err)
	}
}

func TestInstaller_CommittedUnverifiedLocationIsNotReported(t *testing.T) {
	dir := t.TempDir()
	inst := publicationTestInstaller(t)
	inst.FS = interceptPublisher{afterPublish: func(path string) error {
		return &domain.CommittedPublicationError{RequestedPath: path, Cause: errors.New("destination identity changed")}
	}}
	result, err := inst.Run(context.Background(), Input{
		Owner: "o", Repo: "r", Tag: "v1", InstallDir: dir, OutputName: "plug", Target: testTarget(),
	})
	var committed *domain.CommittedPublicationError
	if !errors.As(err, &committed) || committed.RequestedPath != filepath.Join(dir, "plug") {
		t.Fatalf("expected committed outcome with requested path, got %v", err)
	}
	if result.ResolvedInstallPath != "" || result.ReleaseRef != "v1" {
		t.Fatalf("unverified location reported or committed metadata lost: %+v", result)
	}
}
