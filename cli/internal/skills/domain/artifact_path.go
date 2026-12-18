package domain

import (
	"fmt"
	"path/filepath"
	"strings"
)

// ValidateSkillName is the shared legacy authoring name contract.
func ValidateSkillName(name string) error {
	if name == "" {
		return fmt.Errorf("skill name is empty")
	}
	for _, r := range name {
		if r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			continue
		}
		return fmt.Errorf("invalid skill name %q", name)
	}
	if reservedArtifactName(name) {
		return fmt.Errorf("invalid skill name %q: reserved artifact name", name)
	}
	return nil
}

// CanonicalArtifactPath identifies an admissible generator destination, not its
// ownership. It accepts native separators but never cleans traversal or aliases.
func CanonicalArtifactPath(rel string) (string, error) {
	canonical := filepath.ToSlash(rel)
	parts := strings.Split(canonical, "/")
	name, ok := artifactSkillName(parts)
	if !ok || ValidateSkillName(name) != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("invalid generated artifact path %q", rel)
	}
	return canonical, nil
}

func artifactSkillName(parts []string) (string, bool) {
	if len(parts) == 2 && parts[0] == "commands" && strings.HasSuffix(parts[1], ".md") {
		return strings.TrimSuffix(parts[1], ".md"), true
	}
	if len(parts) == 5 && parts[0] == "generated" && parts[1] == "skills" && parts[4] == "SKILL.md" {
		switch Agent(parts[2]) {
		case AgentClaude, AgentCodex:
			return parts[3], true
		}
	}
	return "", false
}

func reservedArtifactName(name string) bool {
	name = strings.ToUpper(name)
	switch name {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	return len(name) == 4 && (strings.HasPrefix(name, "COM") || strings.HasPrefix(name, "LPT")) && name[3] >= '1' && name[3] <= '9'
}

// ValidateArtifactBatch rejects ambiguous destinations before any filesystem
// mutation. Case aliases are refused on every host for portable generation.
func ValidateArtifactBatch(artifacts []Artifact, stale []string) error {
	if len(artifacts) > maxArtifactReceiptEntries || len(stale) > maxArtifactReceiptEntries-len(artifacts) {
		return fmt.Errorf("artifact batch entry limit exceeded")
	}
	seen := make(map[string]string, len(artifacts)+len(stale))
	for _, artifact := range artifacts {
		if err := claimArtifactPath(seen, artifact.RelPath); err != nil {
			return err
		}
	}
	for _, rel := range stale {
		if err := claimArtifactPath(seen, rel); err != nil {
			return err
		}
	}
	return nil
}

func claimArtifactPath(seen map[string]string, rel string) error {
	canonical, err := CanonicalArtifactPath(rel)
	if err != nil {
		return err
	}
	key := strings.ToLower(canonical)
	if previous, exists := seen[key]; exists {
		return fmt.Errorf("conflicting generated artifact paths %q and %q", previous, rel)
	}
	seen[key] = rel
	return nil
}
