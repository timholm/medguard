package verify

import (
	"strings"

	"github.com/timholm/medguard/pkg/types"
)

// temporalModifiers are phrases that indicate a historical or family finding
// rather than a current condition — relevant to principal/secondary diagnosis
// selection rules.
var temporalModifiers = []string{
	"history of",
	"h/o",
	"hx of",
	"prior history of",
	"past history of",
	"past medical history",
	"pmh",
	"remote history",
	"previously",
	"in the past",
	"family history",
	"fhx",
	"fh:",
	"chronic",          // chronic but not acute
	"long-standing",
	"old",
}

// acuteIndicators suggest a current/acute presentation.
var acuteIndicators = []string{
	"acute", "current", "new onset", "new-onset", "presenting with",
	"presenting", "admitted for", "reason for visit", "chief complaint",
	"this admission", "today", "tonight", "this morning", "active",
}

// TemporalChecker flags codes whose descriptions imply an acute condition but
// the note only references the condition historically.
type TemporalChecker struct{}

// NewTemporalChecker returns a TemporalChecker.
func NewTemporalChecker() *TemporalChecker { return &TemporalChecker{} }

// Check returns a WARNING (not FAIL) when the code description contains an
// acute indicator but the note only references the condition in a historical
// context.  A WARNING is not grounds for rejection but should be surfaced to
// reviewers.
func (t *TemporalChecker) Check(code types.ICDCode, noteText string) types.FindingDetail {
	desc := strings.ToLower(code.Description)
	lower := strings.ToLower(noteText)

	// Does the ICD description imply an acute condition?
	descIsAcute := false
	for _, ai := range acuteIndicators {
		if strings.Contains(desc, ai) {
			descIsAcute = true
			break
		}
	}

	if !descIsAcute {
		// Not acute by description — temporal check not applicable.
		return types.FindingDetail{
			Layer:   types.LayerTemporal,
			Status:  types.StatusPass,
			Message: "temporal check not applicable (code not acute-specific)",
			Score:   1.0,
		}
	}

	// Is there an acute indicator in the note near the finding?
	for _, ai := range acuteIndicators {
		if strings.Contains(lower, ai) {
			return types.FindingDetail{
				Layer:   types.LayerTemporal,
				Status:  types.StatusPass,
				Message: "acute presentation confirmed in note",
				Score:   1.0,
			}
		}
	}

	// Only historical references present?
	for _, hm := range temporalModifiers {
		if strings.Contains(lower, hm) {
			return types.FindingDetail{
				Layer:   types.LayerTemporal,
				Status:  types.StatusWarning,
				Message: "acute code assigned but note may only reference a historical finding ('" + hm + "' found)",
				Score:   0.5,
			}
		}
	}

	return types.FindingDetail{
		Layer:   types.LayerTemporal,
		Status:  types.StatusPass,
		Message: "no conflicting temporal context found",
		Score:   1.0,
	}
}
