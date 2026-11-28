package gemini

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
)

func TestGeminiLeaseEmptinessRestartsHeldEnumeration(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	lease := filepath.Join(base, geminiInventoryLease)
	if err := os.Mkdir(lease, 0755); err != nil {
		t.Fatal(err)
	}
	profile, err := openGeminiInventoryProfile(base)
	if err != nil {
		t.Fatal(err)
	}
	defer profile.root.Close()
	held, err := profile.openLease()
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	if err := os.WriteFile(filepath.Join(lease, "foreign"), []byte("retain"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := emptyGeminiInventoryDirectory(held); err == nil {
		t.Fatal("exhausted cursor concealed a newly added entry")
	}
}

func TestGeminiSettlementRejectsChangedRootOrLease(t *testing.T) {
	for _, mode := range []string{"root", "ancestor", "lease", "lease-unlinked"} {
		t.Run(mode, func(t *testing.T) {
			base, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			parent := filepath.Join(base, "parent")
			root := filepath.Join(parent, ".gemini")
			if err := os.MkdirAll(filepath.Join(root, geminiInventoryLease), 0755); err != nil {
				t.Fatal(err)
			}
			profile, err := openGeminiInventoryProfile(root)
			if err != nil {
				t.Fatal(err)
			}
			defer profile.root.Close()
			held, err := profile.openLease()
			if err != nil {
				t.Fatal(err)
			}
			defer held.Close()
			path := filepath.Join(root, geminiInventoryLease)
			if mode == "root" {
				path = root
			}
			if mode == "ancestor" {
				path = parent
			}
			if mode == "lease-unlinked" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.Rename(path, path+"-foreign"); err != nil {
				t.Skipf("host prevents replacement of held directory: %v", err)
			}
			if err := os.Mkdir(path, 0755); err != nil {
				t.Fatal(err)
			}
			if err := profile.validateLease(held); err == nil {
				t.Fatal("replacement was accepted as original profile/lease authority")
			}
		})
	}
}

func TestGeminiOtherInventoryDoesNotEnterSettlement(t *testing.T) {
	calls := 0
	runner := geminiSettlementRunner{run: func(context.Context, legacyports.Command) (legacyports.CommandResult, error) {
		calls++
		return legacyports.CommandResult{Stdout: []byte("original")}, nil
	}}
	got, err := runGeminiInventoryCommand(context.Background(), clients.Env{Runner: runner}, "unused", legacyports.Command{Argv: []string{"gemini", "mcp", "list"}})
	if err != nil || calls != 1 || string(got.Stdout) != "original" {
		t.Fatal("other inventory entered Skill settlement", calls, err)
	}
}

func TestGeminiSettlementRejectsSymlinkLease(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(base, "foreign")
	if err := os.Mkdir(foreign, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, filepath.Join(base, geminiInventoryLease)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	profile, err := openGeminiInventoryProfile(base)
	if err != nil {
		t.Fatal(err)
	}
	defer profile.root.Close()
	held, err := profile.openLease()
	if held != nil {
		held.Close()
	}
	if err == nil || held != nil {
		t.Fatal("symlink lease accepted")
	}
}

func TestGeminiColdProfileRejectsNativeCreatedAlias(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, ".gemini")
	profile, err := openGeminiInventoryProfile(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = profile.root.Close() }()
	foreign := filepath.Join(base, "foreign")
	if err := os.Mkdir(foreign, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(foreign, path); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := profile.observeCreated(); err == nil {
		t.Fatal("native-created alias replaced original missing profile authority")
	}
}

func TestGeminiRemovedLeaseFinalObservation(t *testing.T) {
	modes := []string{"removed", "renamed"}
	if runtime.GOOS == "darwin" {
		modes = append(modes, "renamed-then-removed")
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			base, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(base, geminiInventoryLease)
			if err := os.Mkdir(path, 0755); err != nil {
				t.Fatal(err)
			}
			profile, err := openGeminiInventoryProfile(base)
			if err != nil {
				t.Fatal(err)
			}
			defer profile.root.Close()
			held, err := profile.openLease()
			if err != nil {
				t.Fatal(err)
			}
			defer held.Close()
			removed, closeObservation, err := observeGeminiInventoryRemoval(held)
			if err != nil {
				t.Fatal(err)
			}
			defer closeObservation()
			if mode == "removed" {
				err = os.Remove(path)
			} else {
				err = os.Rename(path, path+"-foreign")
			}
			if err != nil {
				t.Fatal(err)
			}
			if mode == "renamed-then-removed" {
				if err := os.Remove(path + "-foreign"); err != nil {
					t.Fatal(err)
				}
			}
			err = profile.settled(held, removed)
			if (err == nil) != (mode == "removed") {
				t.Fatalf("held directory final observation mode=%s err=%v", mode, err)
			}
		})
	}
}
