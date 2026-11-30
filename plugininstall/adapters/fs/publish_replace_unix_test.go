//go:build !windows

package fs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestPublishFileAtomicStickyReplacementPolicy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		parent unix.Stat_t
		target unix.Stat_t
		want   bool
	}{
		{"private foreign regular", unix.Stat_t{Mode: 0o700}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 1002}, true},
		{"sticky own regular", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 1001}, true},
		{"sticky root regular", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 0}, true},
		{"sticky foreign regular", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFREG, Uid: 1002}, false},
		{"sticky own symlink", unix.Stat_t{Mode: 0o1777}, unix.Stat_t{Mode: unix.S_IFLNK, Uid: 1001}, false},
		{"private special file", unix.Stat_t{Mode: 0o700}, unix.Stat_t{Mode: unix.S_IFIFO, Uid: 1001}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateUnixReplacementTarget(tc.parent, tc.target, 1001); (err == nil) != tc.want {
				t.Fatalf("replacement policy: %v, want allowed=%v", err, tc.want)
			}
		})
	}
}

func TestPublishFileAtomicRefusesForeignTargetInStickyDirectory(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("real foreign-owner fixture requires root")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, os.ModeSticky|0o777); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "plugin")
	if err := os.WriteFile(target, []byte("foreign"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(target, 65534, 65534); err != nil {
		t.Fatal(err)
	}
	err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin", strings.NewReader("new"), 3, 0o755, true)
	if err == nil || !strings.Contains(err.Error(), "untrusted owner") {
		t.Errorf("foreign target was not refused: %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "foreign" {
		t.Fatalf("foreign bytes changed: %q %v", got, err)
	}
}

func TestPublishFileAtomicRefusesUntrustedDirectoryAncestor(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("real foreign-owner ancestor fixture requires root")
	}
	for _, tc := range []struct {
		name  string
		owner int
		mode  os.FileMode
	}{
		{"foreign owner", 65534, 0o755},
		{"foreign owner sticky", 65534, os.ModeSticky | 0o777},
		{"root writable without sticky", 0, 0o777},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			ancestor := filepath.Join(root, "ancestor")
			dir := filepath.Join(ancestor, "install")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			if tc.owner != 0 {
				if err := os.Chown(ancestor, tc.owner, tc.owner); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(ancestor, tc.mode); err != nil {
				t.Fatal(err)
			}
			err := (OS{}).PublishFileAtomic(context.Background(), dir, "plugin",
				strings.NewReader("new"), 3, 0o755, false)
			if err == nil || !strings.Contains(err.Error(), "install directory ancestor") {
				t.Fatalf("untrusted ancestor was not refused: %v", err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 0 {
				t.Fatalf("refusal left a staged or published object: entries=%v err=%v", entries, err)
			}
		})
	}
}


func TestVerifyUnixPublicationParentUsesHeldDirectoryIdentity(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("real foreign-owner fixture requires root")
	}

	root := t.TempDir()
	trustedDir := filepath.Join(root, "trusted", "install")
	untrustedParent := filepath.Join(root, "foreign-parent")
	untrustedDir := filepath.Join(untrustedParent, "install")
	aliasDir := filepath.Join(root, "foreign-alias")
	for _, dir := range []string{trustedDir, untrustedDir, aliasDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chown(untrustedParent, 65534, 65534); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(untrustedParent, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(aliasDir, 65534, 65534); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(aliasDir, 0o777); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name        string
		heldTarget  string
		newTarget   string
		wantFailure bool
	}{
		{
			name:       "trusted held directory is checked despite untrusted alias retarget",
			heldTarget: trustedDir,
			newTarget:  untrustedDir,
		},
		{
			name:        "untrusted held directory is rejected despite trusted alias retarget",
			heldTarget:  untrustedDir,
			newTarget:   trustedDir,
			wantFailure: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			alias := filepath.Join(aliasDir, "install")
			if err := os.Remove(alias); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.heldTarget, alias); err != nil {
				t.Fatal(err)
			}
			canonical, err := filepath.EvalSymlinks(alias)
			if err != nil {
				t.Fatal(err)
			}
			chain, err := openUnixDirectoryChain(canonical)
			if err != nil {
				t.Fatal(err)
			}
			defer chain.Close()

			if err := os.Remove(alias); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.newTarget, alias); err != nil {
				t.Fatal(err)
			}

			err = verifyUnixPublicationParent(chain)
			if tc.wantFailure {
				if err == nil || !strings.Contains(err.Error(), "untrusted owner") {
					t.Fatalf("held untrusted directory was not rejected after alias retarget: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("held trusted directory was affected by alias retarget: %v", err)
			}
		})
	}
}


type symlinkRebindingReader struct {
	link    string
	target  string
	source  *strings.Reader
	rebound bool
}

func (reader *symlinkRebindingReader) Read(buffer []byte) (int, error) {
	if !reader.rebound {
		reader.rebound = true
		if err := os.Remove(reader.link); err != nil {
			return 0, err
		}
		if err := os.Symlink(reader.target, reader.link); err != nil {
			return 0, err
		}
	}
	return reader.source.Read(buffer)
}

func TestPublishFileAtomicUsesOpenedDirectoryAfterRequestedSymlinkRebind(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "first")
	second := filepath.Join(root, "second")
	for _, directory := range []string{first, second} {
		if err := os.Mkdir(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(root, "install")
	if err := os.Symlink(first, link); err != nil {
		t.Fatal(err)
	}
	reader := &symlinkRebindingReader{link: link, target: second, source: strings.NewReader("new")}
	if err := (OS{}).PublishFileAtomic(context.Background(), link, "plugin", reader, 3, 0o755, false); err != nil {
		t.Fatalf("publish through the originally opened directory: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(first, "plugin"))
	if err != nil || string(got) != "new" {
		t.Fatalf("publication did not remain bound to the opened directory: %q %v", got, err)
	}
	if _, err := os.Lstat(filepath.Join(second, "plugin")); !os.IsNotExist(err) {
		t.Fatalf("publication followed the rebound request symlink: %v", err)
	}
}

func TestPublishFileAtomicDirectoryChainDetectsReplacedAncestor(t *testing.T) {
	root := t.TempDir()
	ancestor := filepath.Join(root, "ancestor")
	install := filepath.Join(ancestor, "install")
	if err := os.MkdirAll(install, 0o700); err != nil {
		t.Fatal(err)
	}
	chain, err := openUnixDirectoryChain(install)
	if err != nil {
		t.Fatal(err)
	}
	defer chain.Close()

	moved := filepath.Join(root, "moved")
	if err := os.Rename(ancestor, moved); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(install, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := verifyUnixPublicationParent(chain); err == nil {
		t.Fatal("publication parent verification accepted a replaced ancestor")
	}
}
