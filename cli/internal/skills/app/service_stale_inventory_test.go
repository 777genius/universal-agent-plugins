package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestGeneratePreservesUnmanagedCommand(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"claude", "codex"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			writeStaleInventoryFixture(t, root)
			svc := Service{}
			result, err := svc.Generate(RenderOptions{Root: root, Target: target})
			if err != nil {
				t.Fatal(err)
			}
			old := filepath.Join("commands", "old.md")
			if !slices.Contains(result.StalePaths, old) {
				t.Fatalf("missing observed stale candidate: %v", result.StalePaths)
			}
			if err := svc.RemoveArtifacts(root, result.StalePaths); err != nil {
				t.Fatal(err)
			}
			body, err := os.ReadFile(filepath.Join(root, "commands", "playbook.md"))
			if err != nil || string(body) != "handwritten bytes\n" {
				t.Fatalf("foreign command changed: %q, %v", body, err)
			}
			if _, err := os.Stat(filepath.Join(root, old)); !os.IsNotExist(err) {
				t.Fatalf("observed stale candidate was not removed: %v", err)
			}
		})
	}
}

func writeStaleInventoryFixture(t *testing.T, root string) {
	t.Helper()
	const skill = `---
name: playbook
description: docs only skill
execution_mode: docs_only
supported_agents:
  - claude
---

# Playbook

## What it does

x

## When to use

y

## How to run

z

## Constraints

- c
`
	files := map[string]string{
		"skills/playbook/SKILL.md": skill,
		"commands/playbook.md":     "handwritten bytes\n",
		"commands/old.md":          "This file is generated from `skills/old/SKILL.md`\nRegenerate with `plugin-kit-ai skills generate`.\n",
	}
	for rel, body := range files {
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
