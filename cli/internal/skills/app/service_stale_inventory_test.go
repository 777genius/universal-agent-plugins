package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGeneratePreservesUnmanagedCommand(t *testing.T) {
	for _, target := range []string{"claude", "codex"} {
		t.Run(target, func(t *testing.T) {
			isolatedArtifactServiceHome(t)
			root := t.TempDir()
			writeStaleInventoryFixture(t, root)
			svc := Service{}
			result, err := svc.GenerateAndApply(t.Context(), RenderOptions{Root: root, Target: target})
			if err != nil {
				t.Fatal(err)
			}
			old := filepath.Join("commands", "old.md")
			if slices.Contains(result.StalePaths, old) {
				t.Fatalf("foreign generated marker became stale authority: %v", result.StalePaths)
			}
			body, err := os.ReadFile(filepath.Join(root, "commands", "playbook.md"))
			if err != nil || string(body) != "handwritten bytes\n" {
				t.Fatalf("foreign command changed: %q, %v", body, err)
			}
			body, err = os.ReadFile(filepath.Join(root, old))
			if err != nil || !strings.Contains(string(body), "This file is generated") {
				t.Fatalf("unowned generated-marker document changed: %q %v", body, err)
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
