package verify

import (
	"github.com/timholm/medguard/pkg/types"
)

// Verifier is the main orchestrator for the multi-layer verification pipeline.
// It runs all enabled layers in order and aggregates their findings.
type Verifier struct {
	format    *FormatChecker
	evidence  *EvidenceChecker
	negation  *NegationChecker
	temporal  *TemporalChecker
	exclusion *ExclusionChecker
}

// Config configures the Verifier.
type Config struct {
	EvidenceThreshold    float64
	NegationWindowTokens int
	ExclusionRules       []ExclusionRule
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		EvidenceThreshold:    DefaultEvidenceThreshold,
		NegationWindowTokens: 12,
	}
}

// New creates a Verifier from a Config.
func New(cfg Config) *Verifier {
	var exc *ExclusionChecker
	if len(cfg.ExclusionRules) > 0 {
		exc = NewExclusionCheckerWithRules(cfg.ExclusionRules)
	} else {
		exc = NewExclusionChecker()
	}
	return &Verifier{
		format:    NewFormatChecker(),
		evidence:  NewEvidenceChecker(cfg.EvidenceThreshold),
		negation:  NewNegationChecker(cfg.NegationWindowTokens),
		temporal:  NewTemporalChecker(),
		exclusion: exc,
	}
}

// VerifyCode runs all layers for a single code against the clinical note.
// coOccurring is the full list of candidate codes in the encounter (used for
// exclusion checks).
func (v *Verifier) VerifyCode(
	code types.ICDCode,
	noteText string,
	coOccurring []types.ICDCode,
	skipLayers map[string]bool,
) types.CodeVerificationResult {
	var findings []types.FindingDetail

	// Layer 1: Format
	if !skipLayers[string(types.LayerFormat)] {
		findings = append(findings, v.format.Check(code))
	}

	// Short-circuit: format failure means downstream checks are meaningless.
	if hasFailure(findings) {
		return buildResult(code, findings)
	}

	// Layer 2: Evidence
	if !skipLayers[string(types.LayerEvidence)] {
		findings = append(findings, v.evidence.Check(code, noteText))
	}

	// Layer 3: Negation
	if !skipLayers[string(types.LayerNegation)] {
		findings = append(findings, v.negation.Check(code, noteText))
	}

	// Layer 4: Temporal
	if !skipLayers[string(types.LayerTemporal)] {
		findings = append(findings, v.temporal.Check(code, noteText))
	}

	// Layer 5: Exclusion (requires co-occurring codes)
	if !skipLayers[string(types.LayerExclusion)] && len(coOccurring) > 0 {
		findings = append(findings, v.exclusion.CheckPair(code, coOccurring))
	}

	return buildResult(code, findings)
}

// --- helpers ---

func hasFailure(findings []types.FindingDetail) bool {
	for _, f := range findings {
		if f.Status == types.StatusFail {
			return true
		}
	}
	return false
}

func buildResult(code types.ICDCode, findings []types.FindingDetail) types.CodeVerificationResult {
	accepted := !hasFailure(findings)
	score := computeScore(findings)
	return types.CodeVerificationResult{
		Code:         code,
		Accepted:     accepted,
		Findings:     findings,
		OverallScore: score,
	}
}

// computeScore averages the per-layer scores, down-weighting warnings.
func computeScore(findings []types.FindingDetail) float64 {
	if len(findings) == 0 {
		return 0
	}
	var sum float64
	for _, f := range findings {
		switch f.Status {
		case types.StatusPass:
			sum += f.Score
			if sum == 0 {
				sum = 1.0 // default to 1 for pass with no explicit score
			}
		case types.StatusWarning:
			sum += 0.5
		case types.StatusFail:
			sum += 0
		}
	}
	return sum / float64(len(findings))
}
