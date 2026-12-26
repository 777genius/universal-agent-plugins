package agentpluginscli

import (
	"strings"
	"testing"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/skillspicker"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/skillsource"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

func TestNamedSkillReportsRejectionWithoutSelectingByFolder(t *testing.T) {
	candidates := map[string]skillsource.Candidate{
		"1": {ID: "1", Path: "skills/lark-drive", Status: "invalid", Diagnostics: []string{"skill_metadata_type"}},
		"2": {ID: "2", Path: "skills/other", Name: "renamed", Status: "available"},
	}
	catalog := skillspicker.Catalog{Complete: true}
	_, err := explicitSkillCandidates(catalog, candidates, []string{"lark-drive"}, false)
	if err == nil || !strings.Contains(err.Error(), "metadata must be an object with string values") {
		t.Fatalf("rejection cause lost: %v", err)
	}
	selected, err := explicitSkillCandidates(catalog, candidates, []string{"other"}, false)
	if err == nil || len(selected) != 0 {
		t.Fatalf("available Skill selected by folder name: %v %v", selected, err)
	}
}

func TestSkippedComponentLinesNameTheRecordedCause(t *testing.T) {
	lines := skippedComponentLines(domain.DeliveryPlan{
		ClientID: domain.ClientCodex,
		Components: []domain.ComponentDecision{{
			Kind: domain.ComponentMCPServer, Name: "docs",
			Support: domain.SupportUnsupported, Reason: "stdio_runtime_unavailable",
		}},
		Diagnostics: []domain.Diagnostic{{
			Boundary: domain.BoundaryMCPServer, Item: "docs",
			Code: "stdio_runtime_unavailable", Message: `requires executable "uvx" on PATH`,
		}},
	})
	if len(lines) != 1 || !strings.Contains(lines[0], `requires executable "uvx"`) || strings.Contains(lines[0], "not supported") {
		t.Fatalf("lines=%q", lines)
	}
}
