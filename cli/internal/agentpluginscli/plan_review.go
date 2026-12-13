package agentpluginscli

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/777genius/plugin-kit-ai/cli/internal/agentpluginscli/prompt"
	"github.com/777genius/plugin-kit-ai/cli/internal/terminaltheme"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/usecase"
)

const (
	defaultInstallReviewWidth = 92
	minimumInstallReviewWidth = 40

	catalogNotTestedWarning        = "catalog_not_tested"
	catalogSchemaOnlyWarning       = "catalog_schema_only"
	catalogRuntimeNotTestedWarning = "catalog_runtime_not_tested"
	verifySelectedClientAction     = "verify the plugin in the selected client before relying on it"
)

type installReviewStyles struct {
	enabled                        bool
	title, label, success, warning lipgloss.Style
	failure                        lipgloss.Style
}

type installReviewRenderer struct {
	width  int
	styles installReviewStyles
}

type sharedInstallReview struct {
	warnings, actions []string
}

func renderInstallReview(writer io.Writer, envelope domain.PackageEnvelope, results []usecase.AddResult) error {
	return renderInstallReviewAtWidth(writer, envelope, results, installReviewWidth(writer))
}

func renderInstallReviewAtWidth(writer io.Writer, envelope domain.PackageEnvelope, results []usecase.AddResult, width int) error {
	checked := &planWriter{writer: writer}
	renderer := newInstallReviewRenderer(width, terminaltheme.For(unwrapPlanWriters(writer)).Enabled)
	_, err := fmt.Fprintln(checked, renderer.render(envelope, results))
	if err != nil {
		return err
	}
	return checked.err
}

func newInstallReviewRenderer(width int, color bool) installReviewRenderer {
	width = max(minimumInstallReviewWidth, width)
	plain := lipgloss.NewStyle()
	styles := installReviewStyles{title: plain, label: plain, success: plain, warning: plain, failure: plain}
	if color {
		styles.enabled = true
		styles.title = plain.Bold(true)
		styles.label = plain.Bold(true).Foreground(terminaltheme.Color(terminaltheme.Label))
		styles.success = plain.Bold(true).Foreground(terminaltheme.Color(terminaltheme.Success))
		styles.warning = plain.Bold(true).Foreground(terminaltheme.Color(terminaltheme.Warning))
		styles.failure = plain.Bold(true).Foreground(terminaltheme.Color(terminaltheme.Error))
	}
	return installReviewRenderer{width: width, styles: styles}
}

func (r installReviewRenderer) render(envelope domain.PackageEnvelope, results []usecase.AddResult) string {
	results, shared := prepareInstallReview(results)
	var b strings.Builder
	b.WriteString(r.styles.title.Render("Install plan"))
	b.WriteString("\n\n")

	identity := strings.TrimSpace(prompt.SafeText(envelope.Manifest.Name) + " " + prompt.SafeText(envelope.Manifest.Version))
	if identity == "" {
		identity = "Plugin"
	}
	b.WriteString(r.styles.title.Render(identity))
	b.WriteString("\n")
	scope := reviewScope(results)
	b.WriteString(r.labeledLine("Scope", fmt.Sprintf("%s  ·  Clients %d", scope, len(results))))
	b.WriteString("\n")
	b.WriteString(r.labeledLine("Source", r.sourceValue(envelope.Source)))

	revision := shortReviewDigest(envelope.Source.ResolvedRevision)
	tree := shortReviewDigest(envelope.TreeDigest)
	if revision != "" || tree != "" {
		b.WriteString("\n")
		if r.width < 60 && revision != "" && tree != "" {
			b.WriteString(r.labeledLine("Commit", revision))
			b.WriteString("\n")
			b.WriteString(r.labeledLine("Tree", tree))
		} else {
			var provenance []string
			if revision != "" {
				provenance = append(provenance, r.styles.label.Render("Commit")+" "+revision)
			}
			if tree != "" {
				provenance = append(provenance, r.styles.label.Render("Tree")+" "+tree)
			}
			b.WriteString(r.wrap(strings.Join(provenance, "  ·  "), 0))
		}
	}

	for _, result := range results {
		b.WriteString("\n\n")
		b.WriteString(r.card(result, envelope.MCP.Servers))
	}
	if note := r.sharedNote(shared); note != "" {
		b.WriteString("\n\n")
		b.WriteString(note)
	}
	return b.String()
}

func (r installReviewRenderer) sourceValue(source domain.SourceIdentity) string {
	target, label, ok := githubReviewLink(source)
	if !ok {
		if label != "" {
			return prompt.SafeText(label)
		}
		return prompt.SafeText(publicPackageSource(source))
	}
	if !r.styles.enabled {
		return target
	}
	return ansi.SetHyperlink(target) + prompt.SafeText(label) + " ↗" + ansi.ResetHyperlink()
}

func (r installReviewRenderer) labeledLine(label, value string) string {
	prefix := r.styles.label.Render(label) + " "
	available := max(8, r.width-ansi.StringWidth(prefix))
	wrapped := ansi.Wrap(value, available, " /")
	lines := strings.Split(wrapped, "\n")
	for index := range lines {
		if index == 0 {
			lines[index] = prefix + lines[index]
		} else {
			lines[index] = strings.Repeat(" ", ansi.StringWidth(prefix)) + lines[index]
		}
	}
	return strings.Join(lines, "\n")
}

func (r installReviewRenderer) card(result usecase.AddResult, servers map[string]domain.MCPServer) string {
	plan := result.Plan
	outerWidth := r.width
	styleWidth := max(22, outerWidth-2)
	// Lip Gloss applies its own grapheme-aware reflow. Keep two spare cells so
	// styled labels and wide glyphs never force a surprise continuation row.
	innerWidth := max(18, styleWidth-4)

	status, statusStyle := reviewPlanStatus(plan, r.styles)
	clientName := reviewClientName(plan.ClientID)
	nameWidth := max(8, innerWidth-ansi.StringWidth(status)-2)
	clientName = ansi.Truncate(prompt.SafeText(clientName), nameWidth, "…")
	headerName := r.styles.title.Render(clientName)
	headerGap := max(1, innerWidth-ansi.StringWidth(headerName)-ansi.StringWidth(status))
	lines := make([]string, 0, 5+len(plan.Components)*2+len(plan.Diagnostics)*2+len(plan.Warnings)+len(plan.UserActions)+len(plan.LocalActions))
	lines = append(lines, headerName+strings.Repeat(" ", headerGap)+statusStyle.Render(status))
	lines = append(lines, r.cardSummaryRows(plan, innerWidth)...)
	lines = append(lines, r.cardComponentRows(plan.Components, servers, innerWidth)...)
	lines = append(lines, r.cardDiagnosticRows(plan, innerWidth)...)

	body := strings.Join(lines, "\n")
	style := lipgloss.NewStyle().Width(styleWidth).Padding(0, 1).Border(lipgloss.RoundedBorder())
	return style.Render(body)
}

func (r installReviewRenderer) cardSummaryRows(plan domain.DeliveryPlan, width int) []string {
	lines := r.cardLabeledRows("Target", prompt.SafeText(string(plan.ClientID)), width)
	packageValue := strings.TrimSuffix(reviewPackageMode(plan.PackageMode), " package")
	if components := reviewComponentSummary(plan.Components); components != "" {
		if packageValue != "" {
			packageValue += "  ·  "
		}
		packageValue += components
	}
	if packageValue != "" {
		lines = append(lines, r.cardLabeledRows("Package", packageValue, width)...)
	}
	lines = append(lines, r.cardLabeledRows("Authentication", reviewStateName(string(plan.Authentication)), width)...)
	lines = append(lines, r.cardLabeledRows("Verification", reviewStateName(string(plan.Verification)), width)...)
	return lines
}

func (r installReviewRenderer) cardComponentRows(components []domain.ComponentDecision, servers map[string]domain.MCPServer, width int) []string {
	var lines []string
	for _, component := range components {
		componentLine := prompt.SafeText(component.Name) + "  ·  " + reviewSupport(component.Support)
		lines = append(lines, r.cardLabeledRows(reviewComponentKind(component.Kind), componentLine, width)...)
		// An unsupported component is not installed, so it runs nothing here.
		if detail := prompt.SafeText(component.Detail); detail != "" && component.Support != domain.SupportUnsupported {
			lines = append(lines, r.cardLabeledRows(reviewDetailLabel(component, servers), detail, width)...)
		}
		if component.Reason != "" {
			lines = append(lines, r.cardLabeledRows("Reason", prompt.SafeText(component.Reason), width)...)
		}
	}
	return lines
}

func (r installReviewRenderer) cardDiagnosticRows(plan domain.DeliveryPlan, width int) []string {
	var lines []string
	diagnosticCodes := make(map[string]bool, len(plan.Diagnostics))
	for _, diagnostic := range plan.Diagnostics {
		diagnosticCodes[diagnostic.Code] = true
		diagnosticCodes[diagnostic.Message] = true
		message := prompt.SafeText(diagnostic.Message)
		if message == "" {
			message = prompt.SafeText(diagnostic.Code)
		}
		lines = append(lines, r.cardLabeledRows(r.diagnosticLabel(diagnostic.Severity), message, width)...)
		if diagnostic.Code != "" && diagnostic.Message != "" {
			lines = append(lines, r.cardLabeledRows("Code", prompt.SafeText(diagnostic.Code), width)...)
		}
	}
	for _, warning := range plan.Warnings {
		if diagnosticCodes[warning] {
			continue
		}
		lines = append(lines, r.cardLabeledRows("Warning", reviewWarningText(warning), width)...)
	}
	for _, action := range append(append([]string(nil), plan.UserActions...), plan.LocalActions...) {
		lines = append(lines, r.cardLabeledRows("Next", prompt.SafeText(action), width)...)
	}
	return lines
}

func (r installReviewRenderer) cardLabeledRows(label, value string, width int) []string {
	styled := r.styles.label.Render(label) + ": "
	switch label {
	case "Warning":
		styled = r.styles.warning.Render("!") + " " + r.styles.label.Render(label) + ": "
	case "Error":
		styled = r.styles.failure.Render("✗") + " " + r.styles.label.Render(label) + ": "
	}
	prefixWidth := ansi.StringWidth(styled)
	wrapped := wrapReviewText(value, max(8, width-prefixWidth), 0)
	if label == "Runs" || label == "Connects to" {
		// Prefer path separators to breaking a launcher name in the middle.
		wrapped = strings.Split(ansi.Wrap(value, max(8, width-prefixWidth), " /"), "\n")
	}
	for index := range wrapped {
		if index == 0 {
			wrapped[index] = styled + wrapped[index]
		} else {
			wrapped[index] = strings.Repeat(" ", prefixWidth) + wrapped[index]
		}
	}
	return wrapped
}

func (r installReviewRenderer) diagnosticLabel(severity domain.Severity) string {
	if severity == domain.SeverityError {
		return "Error"
	}
	if severity == domain.SeverityInfo {
		return "Info"
	}
	return "Warning"
}

func (r installReviewRenderer) sharedNote(shared sharedInstallReview) string {
	if len(shared.warnings) == 0 && len(shared.actions) == 0 {
		return ""
	}
	var lines []string
	lines = append(lines, r.styles.title.Render("For all selected clients"))
	for _, warning := range shared.warnings {
		lines = append(lines, r.wrap("Warning: "+reviewWarningText(warning), 2))
	}
	for _, action := range shared.actions {
		lines = append(lines, r.wrap("Next for all: "+prompt.SafeText(action), 2))
	}
	return strings.Join(lines, "\n")
}

func (r installReviewRenderer) wrap(value string, indent int) string {
	return strings.Join(wrapReviewText(value, r.width, indent), "\n")
}

func prepareInstallReview(results []usecase.AddResult) ([]usecase.AddResult, sharedInstallReview) {
	prepared := make([]usecase.AddResult, len(results))
	for index, result := range results {
		result.Plan.Components = append([]domain.ComponentDecision(nil), result.Plan.Components...)
		result.Plan.Diagnostics = append([]domain.Diagnostic(nil), result.Plan.Diagnostics...)
		result.Plan.Warnings = uniqueReviewStrings(result.Plan.Warnings)
		result.Plan.UserActions = uniqueReviewStrings(result.Plan.UserActions)
		result.Plan.LocalActions = uniqueReviewStrings(result.Plan.LocalActions)
		prepared[index] = result
	}

	shared := sharedInstallReview{}
	for index := range prepared {
		var warnings []string
		for _, warning := range prepared[index].Plan.Warnings {
			switch warning {
			case catalogNotTestedWarning, catalogSchemaOnlyWarning, catalogRuntimeNotTestedWarning:
				// Catalog evidence remains in the structured plan; absence of
				// runtime proof is not an actionable install-plan warning.
			default:
				warnings = append(warnings, warning)
			}
		}
		prepared[index].Plan.Warnings = warnings

		var actions []string
		for _, action := range prepared[index].Plan.UserActions {
			if action == verifySelectedClientAction {
				continue
			}
			actions = append(actions, action)
		}
		prepared[index].Plan.UserActions = actions
	}

	if len(prepared) > 1 {
		shared.warnings = commonReviewStrings(prepared, func(result usecase.AddResult) []string { return result.Plan.Warnings })
		shared.actions = commonReviewStrings(prepared, func(result usecase.AddResult) []string { return result.Plan.UserActions })
		for index := range prepared {
			prepared[index].Plan.Warnings = removeReviewStrings(prepared[index].Plan.Warnings, shared.warnings)
			prepared[index].Plan.UserActions = removeReviewStrings(prepared[index].Plan.UserActions, shared.actions)
		}
	}
	return prepared, shared
}

func commonReviewStrings(results []usecase.AddResult, values func(usecase.AddResult) []string) []string {
	if len(results) == 0 {
		return nil
	}
	var common []string
	for _, candidate := range uniqueReviewStrings(values(results[0])) {
		present := true
		for _, result := range results[1:] {
			if !containsReviewString(values(result), candidate) {
				present = false
				break
			}
		}
		if present {
			common = append(common, candidate)
		}
	}
	return common
}

func uniqueReviewStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func removeReviewStrings(values, removed []string) []string {
	if len(removed) == 0 {
		return values
	}
	set := make(map[string]bool, len(removed))
	for _, value := range removed {
		set[value] = true
	}
	result := values[:0]
	for _, value := range values {
		if !set[value] {
			result = append(result, value)
		}
	}
	return result
}

func containsReviewString(values []string, candidate string) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func reviewPlanStatus(plan domain.DeliveryPlan, styles installReviewStyles) (string, lipgloss.Style) {
	if plan.Status == domain.PlanUnsupported || plan.Authentication == domain.AuthenticationFailed || plan.Verification == domain.VerificationFailed {
		return "✗ BLOCKED", styles.failure
	}
	// A ready plan can use ActivationPrepared while the installer is about to
	// write and verify native client configuration. That is not a user step.
	if plan.Status == domain.PlanManualActivationRequired || plan.Status == domain.PlanPrepared || plan.Activation == domain.ActivationManual || plan.InstallIntent == domain.InstallIntentPrepare {
		return "! MANUAL STEP", styles.warning
	}
	needsReview := plan.Authentication == domain.AuthenticationNotChecked || plan.Authentication == domain.AuthenticationPending || plan.Verification == domain.VerificationNotRun || len(plan.Warnings) > 0
	for _, diagnostic := range plan.Diagnostics {
		needsReview = needsReview || diagnostic.Severity != domain.SeverityInfo
	}
	for _, component := range plan.Components {
		needsReview = needsReview || component.Support == domain.SupportUnsupported
	}
	if needsReview {
		return "! REVIEW", styles.warning
	}
	return "✓ AUTO", styles.success
}

func reviewClientName(id domain.ClientID) string {
	if definition, ok := domain.ClientDefinitionFor(id); ok {
		return definition.DisplayName
	}
	return string(id)
}

func reviewScope(results []usecase.AddResult) string {
	if len(results) == 0 {
		return "user"
	}
	scope := string(results[0].Plan.Scope)
	if scope == "" {
		scope = "user"
	}
	for _, result := range results[1:] {
		candidate := string(result.Plan.Scope)
		if candidate == "" {
			candidate = "user"
		}
		if candidate != scope {
			return "mixed"
		}
	}
	return prompt.SafeText(scope)
}

func reviewPackageMode(mode domain.PackageMode) string {
	switch mode {
	case domain.PackageNative:
		return "Native package"
	case domain.PackageProjection:
		return "Projected package"
	case domain.PackageBridge:
		return "Client bridge"
	case domain.PackagePrepared:
		return "Prepared package"
	case "":
		return ""
	default:
		return reviewStateName(string(mode)) + " package"
	}
}

func reviewStateName(value string) string {
	if value == "" {
		return "not specified"
	}
	return strings.ReplaceAll(prompt.SafeText(value), "_", " ")
}

func reviewSupport(value domain.SupportLevel) string {
	return reviewStateName(string(value))
}
