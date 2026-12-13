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

func TestPublishStagedFileFinalLocationVerification(t *testing.T) {
	for _, tc := range []struct {
		name     string
		verified bool
	}{
		{"verified", true},
		{"unavailable", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			stage, err := createStagedFile(dir)
			if err != nil {
				t.Fatal(err)
			}
			verify := stage.committedPathFunc
			checks := 0
			stage.committedPathFunc = func(name string) string {
				checks++
				path := verify(name)
				if path == "" {
					t.Error("actual publication location was not verified")
				}
				if !tc.verified {
					return ""
				}
				return path
			}
			err = publishStagedFile(context.Background(), stage, dir, "plugin", strings.NewReader("new"), 3, 0o755, false)
			if tc.verified {
				if err != nil {
					t.Fatalf("verified publication failed: %v", err)
				}
			} else {
				var committed *domain.CommittedPublicationError
				if !errors.As(err, &committed) || committed.Destination != "" || committed.RequestedPath != filepath.Join(dir, "plugin") || committed.Cause == nil {
					t.Errorf("expected committed outcome with unavailable location, got %v", err)
				}
			}
			if checks != 1 || !stage.committed {
				t.Errorf("publication was not committed and verified once: %v, checks=%d", stage.committed, checks)
			}
			got, err := os.ReadFile(filepath.Join(dir, "plugin"))
			if err != nil || string(got) != "new" {
				t.Fatalf("committed bytes: %q %v", got, err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 1 {
				t.Fatalf("unexpected staging residue: %v %v", entries, err)
			}
		})
	}
}
