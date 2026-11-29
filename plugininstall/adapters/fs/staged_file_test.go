package fs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Windows may deny renaming the original open staging handle. Exercise the
// same ownership boundary after close on every supported host OS.
func TestPublishFileAtomicStageCustodyAfterClose(t *testing.T) {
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
			f, err := os.CreateTemp(dir, ".plugin-kit-ai-install-*")
			if err != nil {
				t.Fatal(err)
			}
			path := f.Name()
			identity, err := f.Stat()
			if err != nil {
				_ = f.Close()
				t.Fatal(err)
			}
			if err := writeStagedFile(f, strings.NewReader("new"), 3, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(path, path+".saved"); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("foreign"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := publishStagedFile(path, dest, identity, replace); err == nil || !strings.Contains(err.Error(), "staged file identity changed") {
				t.Fatalf("unexpected publication result: %v", err)
			}
			removeOwnedStage(path, identity)
			for name, want := range map[string]string{path: "foreign", path + ".saved": "new"} {
				got, err := os.ReadFile(name)
				if err != nil || string(got) != want {
					t.Fatalf("bytes at %s: %q %v, want %q", name, got, err, want)
				}
			}
			got, err := os.ReadFile(dest)
			if replace {
				if err != nil || string(got) != "old" {
					t.Fatalf("old target lost: %q %v", got, err)
				}
			} else if !os.IsNotExist(err) {
				t.Fatalf("unexpected target: %q %v", got, err)
			}
		})
	}
}
