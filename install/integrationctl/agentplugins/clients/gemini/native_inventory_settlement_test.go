package gemini

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/clients"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	legacyports "github.com/777genius/plugin-kit-ai/install/integrationctl/ports"
)

type geminiSettlementRunner struct {
	run func(context.Context, legacyports.Command) (legacyports.CommandResult, error)
}

func (runner geminiSettlementRunner) Run(ctx context.Context, command legacyports.Command) (legacyports.CommandResult, error) {
	return runner.run(ctx, command)
}

func (runner geminiSettlementRunner) RunWithTreeExitGrace(ctx context.Context, command legacyports.Command, grace time.Duration) (legacyports.CommandResult, error) {
	if grace != time.Second {
		return legacyports.CommandResult{}, errors.New("wrong native tree grace")
	}
	return runner.run(ctx, command)
}

func TestGeminiSkillsInventorySettlesOnlyCleanOrphan(t *testing.T) {
	for _, mode := range []string{"settled", "absent", "cold-settled", "cold-absent", "cold-uncreated", "cold-partial", "persistent", "nonempty", "file", "unclosed", "first-error", "second-error", "second-unclosed", "second-exit", "canceled", "root-replaced", "lease-renamed", "lease-replaced", "second-canceled"} {
		t.Run(mode, func(t *testing.T) { checkGeminiSettlement(t, mode) })
	}
}

func checkGeminiSettlement(t *testing.T, mode string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, ".gemini")
	if mode == "cold-partial" {
		root = filepath.Join(base, "parent", ".gemini")
	}
	cold := mode == "cold-settled" || mode == "cold-absent" || mode == "cold-uncreated" || mode == "cold-partial"
	if !cold {
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
	}
	lease := filepath.Join(root, "projects.json.lock")
	canary := filepath.Join(root, "foreign")
	if cold {
		canary = filepath.Join(base, "foreign")
	}
	if err := os.WriteFile(canary, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	calls := 0
	var firstCommand legacyports.Command
	var firstDeadline time.Time
	runner := geminiSettlementRunner{run: func(actual context.Context, command legacyports.Command) (legacyports.CommandResult, error) {
		calls++
		deadline, ok := actual.Deadline()
		if !ok {
			t.Fatal("inventory lost its total deadline")
		}
		result := legacyports.CommandResult{CleanupComplete: true, Stdout: []byte("last")}
		if calls == 1 {
			firstCommand, firstDeadline = command, deadline
			result.Stdout = []byte("first")
			if cold && mode != "cold-uncreated" && mode != "cold-partial" {
				if err := os.Mkdir(root, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "cold-uncreated" || mode == "cold-partial" {
				if err := os.MkdirAll(filepath.Join(filepath.Dir(root), "projects.json.lock"), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(filepath.Dir(root), "projects.json.lock", "foreign"), []byte("retain"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode != "absent" && mode != "cold-absent" && mode != "cold-uncreated" && mode != "cold-partial" {
				if err := os.Mkdir(lease, 0755); err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case "nonempty":
				if err := os.WriteFile(filepath.Join(lease, "foreign"), []byte("retain"), 0600); err != nil {
					t.Fatal(err)
				}
			case "file":
				if err := os.Remove(lease); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(lease, []byte("retain"), 0600); err != nil {
					t.Fatal(err)
				}
			case "unclosed":
				result.CleanupComplete = false
			case "first-error":
				return result, errors.New("first native failed")
			case "canceled":
				cancel()
			case "root-replaced":
				moved := root + "-held"
				if err := os.Rename(root, moved); err != nil {
					return result, err
				}
				canary = filepath.Join(moved, "foreign")
				if err := os.Mkdir(root, 0700); err != nil {
					t.Fatal(err)
				}
			}
			return result, nil
		}
		if calls != 2 || !reflect.DeepEqual(firstCommand, command) || !deadline.Equal(firstDeadline) {
			t.Fatal("settlement changed command, deadline, or exceeded one extra invocation")
		}
		switch mode {
		case "settled", "cold-settled":
			// Only the native runner fixture removes its own lease, never UAP.
			if err := os.Remove(lease); err != nil {
				t.Fatal(err)
			}
		case "second-error":
			return result, errors.New("settlement failed")
		case "second-unclosed":
			result.CleanupComplete = false
		case "second-exit":
			result.ExitCode = 1
		case "second-canceled":
			cancel()
		case "lease-renamed":
			if err := os.Rename(lease, lease+"-foreign"); err != nil {
				return result, err
			}
			if err := os.Mkdir(lease, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(lease); err != nil {
				t.Fatal(err)
			}
		case "lease-replaced":
			if err := os.Rename(lease, lease+"-foreign"); err != nil {
				return result, err
			}
			if err := os.Mkdir(lease, 0755); err != nil {
				t.Fatal(err)
			}
		}
		return result, nil
	}}
	request := domain.ActivationRequest{}
	request.Client.ConfigRoot = root
	request.Client.ExecutablePath = filepath.Join(base, "official-gemini")
	request.Plan.TargetContext.ProjectRoot = base
	got, err := runGeminiInventory(ctx, clients.Env{Runner: runner}, request, "skills", "list", "--all")
	wantCalls := 1
	if mode == "settled" || mode == "cold-settled" || mode == "persistent" || mode == "second-error" || mode == "second-unclosed" || mode == "second-exit" || mode == "lease-renamed" || mode == "lease-replaced" || mode == "second-canceled" {
		wantCalls = 2
	}
	success := mode == "settled" || mode == "absent" || cold
	if calls != wantCalls || (err == nil) != success {
		t.Fatalf("mode=%s calls=%d result=%+v err=%v", mode, calls, got, err)
	}
	wantOutput := "first"
	if mode == "settled" || mode == "cold-settled" {
		wantOutput = "last"
	}
	if success && string(got.Stdout) != wantOutput {
		t.Fatal("inventory returned a stale command result")
	}
	if body, err := os.ReadFile(canary); err != nil || string(body) != "unchanged" {
		t.Fatal("settlement changed unrelated profile bytes")
	}
	if mode == "root-replaced" {
		lease = filepath.Join(filepath.Dir(canary), "projects.json.lock")
	}
	if mode == "lease-renamed" {
		lease += "-foreign"
	}
	if mode == "cold-uncreated" || mode == "cold-partial" {
		body, err := os.ReadFile(filepath.Join(filepath.Dir(root), "projects.json.lock", "foreign"))
		if err != nil || string(body) != "retain" {
			t.Fatal("unrelated ancestor lease was inspected or changed", err)
		}
	}
	if !success {
		if _, err := os.Lstat(lease); err != nil {
			t.Fatal("UAP removed an unqualified lease", err)
		}
	}
}
