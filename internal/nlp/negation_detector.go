package nlp

import "strings"

// NegationCue is a word or phrase that triggers negation.
// These are based on the NegEx algorithm (Chapman et al. 2001) adapted for
// clinical free text ICD-10 coding contexts.
var negationCues = []string{
	// Pre-negation cues (appear before the finding)
	"no", "not", "without", "denies", "denied", "deny",
	"absence of", "absent", "free of", "negative for",
	"no evidence of", "no signs of", "no sign of",
	"no history of", "no findings of",
	"rule out", "ruled out", "rules out",
	"unlikely", "cannot", "can't", "never",
	"non", "nor",
	// Post-negation cues (appear after the finding)
	"ruled out", "was ruled out", "has been ruled out",
	"unremarkable", "within normal limits", "wnl",
}

// PostNegationCues appear after the clinical finding.
var postNegationCues = []string{
	"ruled out", "was ruled out", "has been ruled out",
	"unremarkable",
}

// PseudoNegationCues prevent false negation (e.g. "no improvement in X" does
// NOT negate the presence of X).
var pseudoNegationCues = []string{
	"no acute", "no change", "no new", "no interval",
	"no further", "no significant change",
}

// NegationWindow is the number of tokens to search after a cue for the target.
const NegationWindow = 12

// NegationResult holds the outcome of a negation check.
type NegationResult struct {
	Negated      bool
	Cue          string
	EvidenceSpan string
}

// NegationDetector applies a window-based NegEx-style algorithm.
type NegationDetector struct {
	windowSize int
}

// NewNegationDetector creates a NegationDetector with the given token window.
// windowSize <= 0 uses the default NegationWindow.
func NewNegationDetector(windowSize int) *NegationDetector {
	if windowSize <= 0 {
		windowSize = NegationWindow
	}
	return &NegationDetector{windowSize: windowSize}
}

// IsNegated returns true when the target phrase appears in a negated context
// within noteText.
func (d *NegationDetector) IsNegated(noteText, targetPhrase string) NegationResult {
	lower := strings.ToLower(noteText)
	target := strings.ToLower(targetPhrase)

	// Find all occurrences of the target in the text.
	for offset := 0; ; {
		idx := strings.Index(lower[offset:], target)
		if idx < 0 {
			break
		}
		absIdx := offset + idx

		// Extract window of text before the target.
		windowStart := absIdx - (d.windowSize * 7) // ~7 chars per token on average
		if windowStart < 0 {
			windowStart = 0
		}
		preWindow := lower[windowStart:absIdx]

		// Check pseudo-negation first — if present, this occurrence is not negated.
		if containsAny(preWindow, pseudoNegationCues) {
			offset = absIdx + len(target)
			continue
		}

		// Check pre-negation cues.
		if cue, ok := findCue(preWindow, negationCues); ok {
			span := extractSpan(noteText, windowStart, absIdx+len(target))
			return NegationResult{Negated: true, Cue: cue, EvidenceSpan: span}
		}

		// Check post-negation cues.
		postEnd := absIdx + len(target) + (d.windowSize * 7)
		if postEnd > len(lower) {
			postEnd = len(lower)
		}
		postWindow := lower[absIdx+len(target) : postEnd]
		if cue, ok := findCue(postWindow, postNegationCues); ok {
			span := extractSpan(noteText, absIdx, absIdx+len(target)+len(cue)+10)
			return NegationResult{Negated: true, Cue: cue, EvidenceSpan: span}
		}

		offset = absIdx + len(target)
	}
	return NegationResult{Negated: false}
}

// IsNegatedTokens performs token-level negation detection using a sliding window.
// targetTokens should be the tokenised form of the ICD code description.
func (d *NegationDetector) IsNegatedTokens(noteTokens []TokenPos, targetTokens []string) NegationResult {
	if len(targetTokens) == 0 || len(noteTokens) == 0 {
		return NegationResult{}
	}

	// Find all positions in noteTokens where the target phrase starts.
	for i := 0; i <= len(noteTokens)-len(targetTokens); i++ {
		match := true
		for j, t := range targetTokens {
			if noteTokens[i+j].Token != t {
				match = false
				break
			}
		}
		if !match {
			continue
		}

		// Look back up to windowSize tokens for a negation cue.
		start := i - d.windowSize
		if start < 0 {
			start = 0
		}
		for k := start; k < i; k++ {
			for _, cue := range negationCues {
				cueToks := Tokenize(cue)
				if k+len(cueToks) <= i {
					allMatch := true
					for l, ct := range cueToks {
						if noteTokens[k+l].Token != ct {
							allMatch = false
							break
						}
					}
					if allMatch {
						spanStart := noteTokens[k].Start
						spanEnd := noteTokens[i+len(targetTokens)-1].End
						return NegationResult{
							Negated:      true,
							Cue:          cue,
							EvidenceSpan: extractSpanByIndex(noteTokens[0].Token, spanStart, spanEnd),
						}
					}
				}
			}
		}
	}
	return NegationResult{}
}

// --- helpers ---

func containsAny(text string, cues []string) bool {
	for _, c := range cues {
		if strings.Contains(text, c) {
			return true
		}
	}
	return false
}

func findCue(text string, cues []string) (string, bool) {
	// Prefer longer cues (more specific match).
	best := ""
	for _, c := range cues {
		if strings.Contains(text, c) && len(c) > len(best) {
			best = c
		}
	}
	return best, best != ""
}

func extractSpan(text string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(text) {
		end = len(text)
	}
	return strings.TrimSpace(text[start:end])
}

func extractSpanByIndex(_ string, start, end int) string {
	// We only have indexes; the caller can reconstruct the span if needed.
	_ = start
	_ = end
	return ""
}
