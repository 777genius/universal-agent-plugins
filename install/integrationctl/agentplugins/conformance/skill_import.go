package conformance

import (
	"context"
	"unicode/utf8"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ParseImportedSkill admits an external raw Skill by its declared canonical
// name. The source directory is provenance, not the installed directory name.
// Installed packages and ordinary local imports must continue to use ParseSkill.
func ParseImportedSkill(ctx context.Context, body []byte) (domain.Skill, error) {
	return parseBoundedSkill(ctx, "", body, true)
}

func parseBoundedSkill(ctx context.Context, directoryName string, body []byte, imported bool) (domain.Skill, error) {
	if err := ctx.Err(); err != nil {
		return domain.Skill{}, err
	}
	if len(body) > DefaultLimits().SkillBytes {
		return domain.Skill{}, &parseFailure{Code: "document_bytes_limit"}
	}
	if !utf8.Valid(body) {
		return domain.Skill{}, &parseFailure{Code: "document_utf8_invalid"}
	}
	if imported {
		frontmatter, err := skillFrontmatter(ctx, body)
		if err != nil {
			return domain.Skill{}, err
		}
		name, err := requiredString(frontmatter, "name")
		if err != nil {
			return domain.Skill{}, err
		}
		return parseSkill(name, body, func([]byte) (map[string]any, error) { return frontmatter, nil }, true)
	}
	return parseSkill(directoryName, body, func(b []byte) (map[string]any, error) { return skillFrontmatter(ctx, b) }, true)
}
