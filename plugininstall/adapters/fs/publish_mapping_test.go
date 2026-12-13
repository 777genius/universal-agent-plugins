package fs

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPublishFileAtomicRejectsRetargetedInstallDirectory(t *testing.T) {
	for _, replace := range []bool{false, true} {
		name := "exclusive"
		if replace {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			original := filepath.Join(root, "original")
			replacement := filepath.Join(root, "replacement")
			for _, dir := range []string{original, replacement} {
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if replace {
				preparePublicationTestDirectory(t, original)
			}
			alias := filepath.Join(root, "requested")
			if err := os.Symlink(original, alias); err != nil {
				if runtime.GOOS == "windows" {
					t.Skipf("directory symlink unavailable: %v", err)
				}
				t.Fatal(err)
			}
			if replace {
				if err := os.WriteFile(filepath.Join(original, "plugin"), []byte("old"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(replacement, "plugin"), []byte("foreign"), 0o600); err != nil {
				t.Fatal(err)
			}
			reader := publishReader{func(p []byte) (int, error) {
				if err := os.Remove(alias); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(replacement, alias); err != nil {
					t.Fatal(err)
				}
				return copy(p, "new"), io.EOF
			}}
			err := (OS{}).PublishFileAtomic(context.Background(), alias, "plugin", reader, 3, 0o755, replace)
			if err == nil || !strings.Contains(err.Error(), "requested install directory identity changed") {
				t.Fatalf("unexpected publication outcome: %v", err)
			}
			got, err := os.ReadFile(filepath.Join(original, "plugin"))
			if replace {
				if err != nil || string(got) != "old" {
					t.Fatalf("old target changed: %q %v", got, err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatalf("unexpected publication into displaced directory: %q %v", got, err)
			}
			got, err = os.ReadFile(filepath.Join(replacement, "plugin"))
			if err != nil || string(got) != "foreign" {
				t.Fatalf("replacement directory changed: %q %v", got, err)
			}
		})
	}
}
