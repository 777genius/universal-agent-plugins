package filesystem

import "embed"

//go:embed templates/*.tmpl
var tmplFS embed.FS

type InitTemplate string

const (
	TemplateGoCommand  InitTemplate = "go-command"
	TemplateCLIWrapper InitTemplate = "cli-wrapper"
	TemplateDocsOnly   InitTemplate = "docs-only"
)

type TemplateData struct {
	SkillName            string
	Description          string
	Command              string
	CommandLine          string
	Runtime              string
	AllowedTools         []string
	CompatibilitySummary []string
	ExecutionNotes       []string
	Body                 string
}

type Repository struct{}

