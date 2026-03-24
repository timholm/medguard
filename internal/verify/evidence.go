package verify

import (
	"strings"

	"github.com/timholm/medguard/internal/nlp"
	"github.com/timholm/medguard/pkg/types"
)

// EvidenceChecker verifies that a clinical note contains textual evidence
// supporting a given ICD-10 code via TF-IDF cosine similarity.
type EvidenceChecker struct {
	// Threshold is the minimum cosine similarity score to accept a code.
	Threshold float64
}

// DefaultEvidenceThreshold is used when no override is supplied.
const DefaultEvidenceThreshold = 0.10

// NewEvidenceChecker returns an EvidenceChecker with the given threshold.
// threshold <= 0 uses DefaultEvidenceThreshold.
func NewEvidenceChecker(threshold float64) *EvidenceChecker {
	if threshold <= 0 {
		threshold = DefaultEvidenceThreshold
	}
	return &EvidenceChecker{Threshold: threshold}
}

// Check determines whether the clinical note contains evidence for the ICD-10
// code by comparing the code description token set to note sentences.
func (e *EvidenceChecker) Check(code types.ICDCode, noteText string) types.FindingDetail {
	desc := code.Description
	if desc == "" {
		desc = descriptionFallback(code.Code)
	}

	// Tokenise the code description (query).
	queryTokens := nlp.RemoveStopWords(nlp.Tokenize(desc))
	if len(queryTokens) == 0 {
		return types.FindingDetail{
			Layer:   types.LayerEvidence,
			Status:  types.StatusWarning,
			Message: "no description available; evidence check skipped",
			Score:   0.5,
		}
	}
	queryTF := nlp.TermFrequency(queryTokens)

	// Score the note at sentence level; take the best sentence score.
	sentences := nlp.Sentences(noteText)
	if len(sentences) == 0 {
		sentences = []string{noteText}
	}

	bestScore := 0.0
	bestSpan := ""
	for _, sent := range sentences {
		sentTokens := nlp.RemoveStopWords(nlp.Tokenize(sent))
		sentTF := nlp.TermFrequency(sentTokens)
		score := nlp.CosineSimilarity(queryTF, sentTF)
		if score > bestScore {
			bestScore = score
			bestSpan = truncate(sent, 200)
		}
	}

	// Also check for exact keyword overlap as a boost.
	keywordScore := keywordOverlapScore(queryTokens, nlp.Tokenize(noteText))
	if keywordScore > bestScore {
		bestScore = keywordScore
	}

	if bestScore >= e.Threshold {
		return types.FindingDetail{
			Layer:        types.LayerEvidence,
			Status:       types.StatusPass,
			Message:      "evidence found in clinical note",
			EvidenceSpan: bestSpan,
			Score:        bestScore,
		}
	}

	return types.FindingDetail{
		Layer:   types.LayerEvidence,
		Status:  types.StatusFail,
		Message: "no sufficient evidence found for code; similarity score " + formatScore(bestScore) + " below threshold " + formatScore(e.Threshold),
		Score:   bestScore,
	}
}

// keywordOverlapScore computes the fraction of query tokens present in the
// note token set.
func keywordOverlapScore(queryTokens, noteTokens []string) float64 {
	if len(queryTokens) == 0 {
		return 0
	}
	noteSet := make(map[string]bool, len(noteTokens))
	for _, t := range noteTokens {
		noteSet[t] = true
	}
	hits := 0
	for _, qt := range queryTokens {
		if noteSet[qt] {
			hits++
		}
	}
	return float64(hits) / float64(len(queryTokens))
}

// descriptionFallback derives a minimal keyword set from the code structure
// when no human-readable description is available.
func descriptionFallback(code string) string {
	code = strings.ToUpper(code)
	if len(code) < 1 {
		return ""
	}
	// Use ICD-10 chapter letter as rough category hint.
	prefix := map[byte]string{
		'A': "infection", 'B': "infection parasitic",
		'C': "neoplasm malignant", 'D': "neoplasm blood",
		'E': "endocrine metabolic", 'F': "mental behavioral",
		'G': "nervous system", 'H': "eye ear",
		'I': "circulatory cardiac", 'J': "respiratory pulmonary",
		'K': "digestive gastrointestinal", 'L': "skin dermatitis",
		'M': "musculoskeletal arthritis", 'N': "genitourinary renal",
		'O': "pregnancy obstetric", 'P': "perinatal newborn",
		'Q': "congenital malformation", 'R': "symptom sign",
		'S': "injury trauma", 'T': "poisoning adverse",
		'V': "accident transport", 'W': "accident fall",
		'X': "accident external", 'Y': "external cause",
		'Z': "status factor encounter",
	}
	if hint, ok := prefix[code[0]]; ok {
		return hint
	}
	return ""
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func formatScore(f float64) string {
	// Simple fixed-point formatter to avoid importing fmt in hot path.
	i := int(f * 100)
	whole := i / 100
	frac := i % 100
	if frac < 10 {
		return itoa(whole) + ".0" + itoa(frac)
	}
	return itoa(whole) + "." + itoa(frac)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	b := make([]byte, 0, 10)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
