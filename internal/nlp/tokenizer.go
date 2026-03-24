// Package nlp provides lightweight clinical-text NLP utilities.
package nlp

import (
	"math"
	"regexp"
	"strings"
	"unicode"
)

var (
	// nonAlpha matches any run of characters that are not alphanumeric or apostrophe.
	nonAlpha = regexp.MustCompile(`[^a-zA-Z0-9']+`)
)

// Tokenize splits text into lowercase tokens, stripping punctuation.
func Tokenize(text string) []string {
	text = strings.ToLower(text)
	parts := nonAlpha.Split(text, -1)
	tokens := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(p, "'")
		if len(p) > 1 {
			tokens = append(tokens, p)
		}
	}
	return tokens
}

// TokenizeWithPositions returns tokens along with their byte offsets in the
// original (lowercased) text.
func TokenizeWithPositions(text string) []TokenPos {
	lower := strings.ToLower(text)
	var result []TokenPos
	start := -1
	for i, r := range lower {
		isWord := unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\''
		if isWord && start == -1 {
			start = i
		} else if !isWord && start != -1 {
			tok := strings.Trim(lower[start:i], "'")
			if len(tok) > 1 {
				result = append(result, TokenPos{Token: tok, Start: start, End: i})
			}
			start = -1
		}
	}
	if start != -1 {
		tok := strings.Trim(lower[start:], "'")
		if len(tok) > 1 {
			result = append(result, TokenPos{Token: tok, Start: start, End: len(lower)})
		}
	}
	return result
}

// TokenPos is a token with its position in the source text.
type TokenPos struct {
	Token string
	Start int
	End   int
}

// Bigrams returns consecutive token pairs.
func Bigrams(tokens []string) []string {
	if len(tokens) < 2 {
		return nil
	}
	out := make([]string, len(tokens)-1)
	for i := range out {
		out[i] = tokens[i] + " " + tokens[i+1]
	}
	return out
}

// --- stop words ---

var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true,
	"of": true, "in": true, "to": true, "is": true, "was": true,
	"with": true, "for": true, "on": true, "at": true, "by": true,
	"that": true, "this": true, "be": true, "are": true, "were": true,
	"has": true, "have": true, "had": true, "not": true, "no": true,
	"as": true, "from": true, "it": true, "its": true, "also": true,
}

// RemoveStopWords filters common stop words from a token list.
func RemoveStopWords(tokens []string) []string {
	out := tokens[:0:0]
	for _, t := range tokens {
		if !stopWords[t] {
			out = append(out, t)
		}
	}
	return out
}

// --- TF-IDF utilities ---

// TermFrequency computes the normalised term frequency for a document.
func TermFrequency(tokens []string) map[string]float64 {
	counts := make(map[string]float64)
	for _, t := range tokens {
		counts[t]++
	}
	n := float64(len(tokens))
	if n == 0 {
		return counts
	}
	for k := range counts {
		counts[k] /= n
	}
	return counts
}

// CosineSimilarity computes cosine similarity between two TF maps.
func CosineSimilarity(a, b map[string]float64) float64 {
	var dot, normA, normB float64
	for k, va := range a {
		normA += va * va
		if vb, ok := b[k]; ok {
			dot += va * vb
		}
	}
	for _, vb := range b {
		normB += vb * vb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// Sentences splits text into sentences on common sentence-ending punctuation.
func Sentences(text string) []string {
	var re = regexp.MustCompile(`[.!?]+\s+`)
	parts := re.Split(text, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
