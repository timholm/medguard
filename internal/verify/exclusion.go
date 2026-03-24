package verify

import (
	"strings"

	"github.com/timholm/medguard/pkg/types"
)

// ExclusionRule represents an ICD-10 "Excludes1" or "Excludes2" note.
// Excludes1 means the two codes cannot be assigned together on the same claim.
// Excludes2 means the excluded condition is not included in the code, but may
// co-exist (can be assigned together).
type ExclusionRule struct {
	Code        string   // The primary code that carries the exclusion note
	Type        string   // "excludes1" or "excludes2"
	ExcludedSet []string // Codes that cannot (excludes1) or need not (excludes2) appear with Code
}

// ExclusionChecker enforces ICD-10 Excludes1 rules.
type ExclusionChecker struct {
	rules []ExclusionRule
}

// NewExclusionChecker returns a checker loaded with the bundled exclusion rules.
func NewExclusionChecker() *ExclusionChecker {
	return &ExclusionChecker{rules: builtinExclusions}
}

// NewExclusionCheckerWithRules creates a checker with custom rules (useful for
// testing and for KB-expanded rules).
func NewExclusionCheckerWithRules(rules []ExclusionRule) *ExclusionChecker {
	return &ExclusionChecker{rules: rules}
}

// CheckPair verifies that code does not violate an Excludes1 rule when
// co-occurring with the other codes in the encounter.
func (ec *ExclusionChecker) CheckPair(code types.ICDCode, coOccurring []types.ICDCode) types.FindingDetail {
	c := NormaliseCode(code.Code)
	coSet := make(map[string]bool, len(coOccurring))
	for _, co := range coOccurring {
		coSet[NormaliseCode(co.Code)] = true
	}

	for _, rule := range ec.rules {
		if rule.Type != "excludes1" {
			continue
		}
		ruleCode := NormaliseCode(rule.Code)

		// Case 1: the candidate code is the rule owner and one of its excluded
		// codes is also in the encounter.
		if c == ruleCode || matchesPrefix(c, ruleCode) {
			for _, exc := range rule.ExcludedSet {
				excNorm := NormaliseCode(exc)
				for co := range coSet {
					if co == excNorm || matchesPrefix(co, excNorm) {
						return types.FindingDetail{
							Layer:   types.LayerExclusion,
							Status:  types.StatusFail,
							Message: "Excludes1 violation: " + c + " cannot be assigned with " + co + " per ICD-10-CM tabular rules",
							Score:   0.0,
						}
					}
				}
			}
		}

		// Case 2: the candidate code is in the excluded set of another rule, and
		// that rule's owner is present in the encounter.
		for _, exc := range rule.ExcludedSet {
			excNorm := NormaliseCode(exc)
			if c == excNorm || matchesPrefix(c, excNorm) {
				if coSet[ruleCode] || prefixInSet(ruleCode, coSet) {
					return types.FindingDetail{
						Layer:   types.LayerExclusion,
						Status:  types.StatusFail,
						Message: "Excludes1 violation: " + c + " cannot be assigned with " + ruleCode + " per ICD-10-CM tabular rules",
						Score:   0.0,
					}
				}
			}
		}
	}

	return types.FindingDetail{
		Layer:   types.LayerExclusion,
		Status:  types.StatusPass,
		Message: "no exclusion rule violations",
		Score:   1.0,
	}
}

// matchesPrefix returns true when code starts with prefix (for category-level
// rules like "J18" matching "J18.9").
func matchesPrefix(code, prefix string) bool {
	if len(code) <= len(prefix) {
		return false
	}
	return strings.HasPrefix(code, prefix)
}

func prefixInSet(prefix string, set map[string]bool) bool {
	for k := range set {
		if strings.HasPrefix(k, prefix) {
			return true
		}
	}
	return false
}

// builtinExclusions is a representative sample of ICD-10-CM Excludes1 rules.
// A production KB would load the complete tabular from the CMS annual release.
var builtinExclusions = []ExclusionRule{
	// Pneumonia — Excludes1: aspiration pneumonia (J69.0) with other bacterial pneumonia
	{Code: "J18", Type: "excludes1", ExcludedSet: []string{"J69.0"}},
	{Code: "J15", Type: "excludes1", ExcludedSet: []string{"J69.0"}},
	// Type 1 and Type 2 diabetes cannot be assigned together
	{Code: "E11", Type: "excludes1", ExcludedSet: []string{"E10"}},
	{Code: "E10", Type: "excludes1", ExcludedSet: []string{"E11"}},
	// Hypertensive chronic kidney disease — Excludes1 with essential hypertension alone
	{Code: "I12", Type: "excludes1", ExcludedSet: []string{"I10"}},
	// Acute MI — Excludes1: subsequent MI within 4 weeks (I22 excludes I21)
	{Code: "I21", Type: "excludes1", ExcludedSet: []string{"I22"}},
	// Fracture healing codes — Excludes1 with traumatic fracture code
	{Code: "M84.3", Type: "excludes1", ExcludedSet: []string{"S52", "S72", "S82"}},
	// Alcohol dependence (F10.2) excludes alcohol abuse (F10.1)
	{Code: "F10.2", Type: "excludes1", ExcludedSet: []string{"F10.1"}},
	// COPD exacerbation excludes acute bronchitis
	{Code: "J44.1", Type: "excludes1", ExcludedSet: []string{"J20"}},
}
