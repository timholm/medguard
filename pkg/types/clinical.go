package types

import "time"

// ClinicalNote represents a single clinical document (discharge summary,
// progress note, op report, etc.).
type ClinicalNote struct {
	// NoteID is a unique identifier for audit purposes.
	NoteID    string    `json:"note_id"`
	NoteType  string    `json:"note_type,omitempty"` // e.g. "discharge_summary"
	Text      string    `json:"text"`
	AuthoredAt time.Time `json:"authored_at,omitempty"`
}

// VerificationRequest bundles a clinical note with one or more candidate ICD-10 codes.
type VerificationRequest struct {
	EncounterID    string       `json:"encounter_id"`
	Note           ClinicalNote `json:"note"`
	CandidateCodes []ICDCode    `json:"candidate_codes"`
	// Options overrides per-request verification behaviour.
	Options VerificationOptions `json:"options,omitempty"`
}

// VerificationOptions controls which pipeline layers run and their thresholds.
type VerificationOptions struct {
	// EvidenceThreshold is the minimum TF-IDF cosine similarity score required to
	// consider a code grounded (default 0.10).
	EvidenceThreshold float64 `json:"evidence_threshold,omitempty"`
	// NegationWindowTokens is the look-back window in tokens for negation cue
	// detection (default 10).
	NegationWindowTokens int `json:"negation_window_tokens,omitempty"`
	// SkipLayers lists layers to skip, e.g. ["temporal"].
	SkipLayers []string `json:"skip_layers,omitempty"`
}
