package verify

import (
	"github.com/timholm/medguard/internal/nlp"
	"github.com/timholm/medguard/pkg/types"
)

// NegationChecker detects whether an ICD-10 code's clinical finding is
// negated (denied/ruled-out) within the clinical note.
type NegationChecker struct {
	detector *nlp.NegationDetector
}

// NewNegationChecker creates a NegationChecker with the given token window.
func NewNegationChecker(windowTokens int) *NegationChecker {
	return &NegationChecker{
		detector: nlp.NewNegationDetector(windowTokens),
	}
}

// Check returns FAIL if the code description is negated in noteText.
func (n *NegationChecker) Check(code types.ICDCode, noteText string) types.FindingDetail {
	desc := code.Description
	if desc == "" {
		desc = descriptionFallback(code.Code)
	}
	if desc == "" {
		return types.FindingDetail{
			Layer:   types.LayerNegation,
			Status:  types.StatusWarning,
			Message: "no description to check negation; skipped",
			Score:   1.0,
		}
	}

	result := n.detector.IsNegated(noteText, desc)
	if result.Negated {
		msg := "finding '" + desc + "' appears negated"
		if result.Cue != "" {
			msg += " (cue: '" + result.Cue + "')"
		}
		return types.FindingDetail{
			Layer:        types.LayerNegation,
			Status:       types.StatusFail,
			Message:      msg,
			EvidenceSpan: result.EvidenceSpan,
			Score:        0.0,
		}
	}
	return types.FindingDetail{
		Layer:   types.LayerNegation,
		Status:  types.StatusPass,
		Message: "no negation detected",
		Score:   1.0,
	}
}
