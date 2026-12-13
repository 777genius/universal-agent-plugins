package securityscan

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

const maxPublishedFindings = 32

type Evaluator struct {
	Scanner     Scanner
	Cache       Cache
	Requirement domain.SecurityRequirement
}

func (evaluator Evaluator) Evaluate(ctx context.Context, input domain.SecurityEvaluationInput) (domain.SecurityAssessment, error) {
	requirement := evaluator.Requirement
	if requirement.Scanner.ID == "" {
		requirement = DefaultRequirement()
	}
	subject := domain.SecuritySubject{TreeDigest: input.TreeDigest, ManifestDigest: input.ManifestDigest}
	view, err := newScanView(input)
	if err != nil {
		return domain.SecurityAssessment{}, err
	}
	if input.Trusted != nil && view == nil {
		trusted := *input.Trusted
		if err := trusted.Validate(requirement, subject); err == nil {
			trusted.Evidence = domain.SecurityEvidenceSignedIndex
			return trusted, nil
		}
	}
	key := CacheKey(subject, requirement)
	if view != nil {
		key = view.cacheKey(key)
	}
	if evaluator.Cache != nil {
		if cached, ok := evaluator.Cache.Load(key); ok && cached.Validate(requirement, subject) == nil {
			cached.Evidence = domain.SecurityEvidenceCache
			return cached, nil
		}
	}
	if evaluator.Scanner == nil {
		return domain.SecurityAssessment{}, errors.New("security scanner is unavailable")
	}
	body, err := evaluator.scan(ctx, input.SnapshotRoot, view)
	if err != nil {
		return domain.SecurityAssessment{}, err
	}
	report, err := decodeReport(body)
	if err != nil {
		return domain.SecurityAssessment{}, err
	}
	assessment, err := assessmentFromReport(subject, requirement, report, body)
	if err != nil {
		return domain.SecurityAssessment{}, err
	}
	assessment.Evidence = domain.SecurityEvidenceLocalScan
	if evaluator.Cache != nil {
		cached := assessment
		cached.Evidence = ""
		if err := evaluator.Cache.Store(key, cached); err != nil {
			return domain.SecurityAssessment{}, fmt.Errorf("store security assessment: %w", err)
		}
	}
	return assessment, nil
}

// scanView is the package as the scanner has to see it when the snapshot alone
// is not what a client receives or not what lintai can read.
type scanView interface {
	cacheKey(base string) string
	materialize(snapshotRoot string) (scratch, root string, err error)
}

// newScanView returns nil when the snapshot is scanned as it is. A format the
// evaluator does not know is refused, so no package is installed unassessed.
func newScanView(input domain.SecurityEvaluationInput) (scanView, error) {
	switch input.FormatID {
	case "", domain.FormatIDAgentPluginsV1:
		view, err := newCommandView(input.PluginName, input.Commands)
		if err != nil || view == nil {
			return nil, err
		}
		return view, nil
	case domain.FormatIDOpenAIPlugin:
		view, err := newNativeView(input.PluginName, input.Commands)
		if err != nil {
			return nil, err
		}
		return view, nil
	default:
		return nil, fmt.Errorf("security assessment does not support package format %q", input.FormatID)
	}
}

// viewCacheKey binds a cached verdict to the view as well as to the package and
// scanner, so a change in what the view contains is never answered from cache.
func viewCacheKey(base, viewDigest string) string {
	digest := sha256.Sum256([]byte(base + "\x00" + viewDigest))
	return hex.EncodeToString(digest[:])
}

// materializeView writes a view of the snapshot into a fresh private directory.
// The caller removes the returned scratch directory.
func materializeView(snapshotRoot, pattern, label string, write func(snapshotRoot, root string) error) (string, string, error) {
	scratch, err := os.MkdirTemp("", pattern)
	if err != nil {
		return "", "", fmt.Errorf("create %s: %w", label, err)
	}
	root := filepath.Join(scratch, "package")
	if err := write(snapshotRoot, root); err != nil {
		_ = os.RemoveAll(scratch)
		return "", "", fmt.Errorf("create %s: %w", label, err)
	}
	return scratch, root, nil
}

func (evaluator Evaluator) scan(ctx context.Context, snapshotRoot string, view scanView) ([]byte, error) {
	if view == nil {
		return evaluator.Scanner.Scan(ctx, snapshotRoot)
	}
	scratch, root, err := view.materialize(snapshotRoot)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	return evaluator.Scanner.Scan(ctx, root)
}

func assessmentFromReport(subject domain.SecuritySubject, requirement domain.SecurityRequirement, report rawReport, rawReportBody []byte) (domain.SecurityAssessment, error) {
	digest := sha256.Sum256(rawReportBody)
	assessment := domain.SecurityAssessment{
		SchemaVersion: domain.SecurityReportSchemaVersion,
		Subject:       subject,
		Scanner:       requirement.Scanner,
		Policy:        requirement.Policy,
		ScannedFiles:  report.Stats.ScannedFiles,
		ReportDigest:  "sha256:" + hex.EncodeToString(digest[:]),
		Findings:      make([]domain.SecurityFinding, 0, min(len(report.Findings), maxPublishedFindings)),
	}
	for _, finding := range report.Findings {
		code := strings.TrimSpace(finding.RuleCode)
		message := strings.TrimSpace(finding.Message)
		if code == "" || message == "" {
			return domain.SecurityAssessment{}, errors.New("lintai report contains an incomplete finding")
		}
		disposition := disposition(code, strings.ToLower(finding.Severity), strings.ToLower(finding.Confidence))
		assessment.Counts.Total++
		if disposition == "blocking" {
			assessment.Counts.Blocking++
		} else {
			assessment.Counts.Warnings++
		}
		line := 0
		if finding.Location.Start != nil {
			line = finding.Location.Start.Line
		}
		assessment.Findings = append(assessment.Findings, domain.SecurityFinding{
			Code: code, Disposition: disposition, Severity: strings.ToLower(finding.Severity), Confidence: strings.ToLower(finding.Confidence),
			Category: strings.ToLower(finding.Category), Path: filepathSlash(strings.TrimSpace(finding.Location.NormalizedPath)), Line: line, Message: message,
		})
	}
	domain.SortSecurityFindings(assessment.Findings)
	if len(assessment.Findings) > maxPublishedFindings {
		assessment.Findings = assessment.Findings[:maxPublishedFindings]
	}
	assessment.Outcome = domain.SecurityNoBlockingFindings
	if assessment.Counts.Blocking > 0 {
		assessment.Outcome = domain.SecurityBlockingFindings
	} else if assessment.Counts.Warnings > 0 {
		assessment.Outcome = domain.SecurityWarnings
	}
	if err := assessment.Validate(requirement, subject); err != nil {
		return domain.SecurityAssessment{}, err
	}
	return assessment, nil
}

func filepathSlash(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}
