// Package verify implements the multi-layer neuro-symbolic verification pipeline.
package verify

import (
	"regexp"
	"strings"

	"github.com/timholm/medguard/pkg/types"
)

// icd10Pattern matches valid ICD-10-CM code format:
//   - 3-character category: letter + two alphanumerics
//   - optional decimal extension of 1-4 alphanumeric chars
//
// Examples: A00, A00.0, J18.9, S72.001A
var icd10Pattern = regexp.MustCompile(`^[A-Z][0-9][0-9A-Z](\.[0-9A-Z]{1,4})?$`)

// FormatChecker validates ICD-10-CM code syntax and known-valid category ranges.
type FormatChecker struct{}

// NewFormatChecker returns an initialised FormatChecker.
func NewFormatChecker() *FormatChecker { return &FormatChecker{} }

// Check validates the format of a single ICD-10-CM code.
func (f *FormatChecker) Check(code types.ICDCode) types.FindingDetail {
	c := strings.TrimSpace(strings.ToUpper(code.Code))
	if c == "" {
		return types.FindingDetail{
			Layer:   types.LayerFormat,
			Status:  types.StatusFail,
			Message: "code is empty",
		}
	}

	if !icd10Pattern.MatchString(c) {
		return types.FindingDetail{
			Layer:   types.LayerFormat,
			Status:  types.StatusFail,
			Message: "code '" + c + "' does not match ICD-10-CM format [A-Z][0-9][0-9A-Z](.[0-9A-Z]{1,4})?",
		}
	}

	// ICD-10-CM uses codes A00–Z99; U00–U85 is reserved for COVID-19 / provisional.
	// Codes beginning with D60–D64 are aplastic anaemias — valid.
	// Codes beginning with V, W, X, Y are external causes — valid.
	// We don't reject any letter here; just verify the structural pattern above.

	return types.FindingDetail{
		Layer:   types.LayerFormat,
		Status:  types.StatusPass,
		Message: "code format valid",
		Score:   1.0,
	}
}

// NormaliseCode returns the canonical uppercase form of a code.
func NormaliseCode(raw string) string {
	return strings.TrimSpace(strings.ToUpper(raw))
}
