package clients

// DetectionAdvice is a closed remediation code. Adapters select the code;
// presentation code owns its allowlisted wording and ignores unknown codes.
type DetectionAdvice uint8

const (
	DetectionAdviceNone DetectionAdvice = iota
	DetectionAdviceAmpSettingsRelocated
)

// DetectionFailureAdvisor classifies private detection errors without exposing
// provider text, paths or environment values. It performs no host I/O.
type DetectionFailureAdvisor interface {
	DetectionFailureAdvice(err error) DetectionAdvice
}
