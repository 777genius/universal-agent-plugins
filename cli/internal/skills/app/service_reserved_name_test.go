package app

import (
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/skills/domain"
)

func TestReservedSkillNameRejectedByAuthoring(t *testing.T) {
	t.Parallel()
	const name = "CoN"
	if _, err := (Service{}).Init(InitOptions{Name: name, OutputDir: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "reserved artifact name") {
		t.Fatalf("Init did not reject reserved name: %v", err)
	}
	doc := domain.SkillDocument{Spec: domain.SkillSpec{
		Name:            name,
		Description:     "test skill",
		ExecutionMode:   domain.ExecutionDocsOnly,
		SupportedAgents: []domain.Agent{domain.AgentClaude},
	}}
	failures := validateSkillMetadata("skills/CoN/SKILL.md", name, doc)
	if len(failures) != 1 || !strings.Contains(failures[0].Message, "reserved artifact name") {
		t.Fatalf("unexpected metadata validation: %+v", failures)
	}
}
