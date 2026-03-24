// Package types defines shared data structures for MedGuard.
package types

import "time"

// VerificationStatus represents the result of a verification check.
type VerificationStatus string

const (
	StatusPass    VerificationStatus = "PASS"
	StatusFail    VerificationStatus = "FAIL"
	StatusWarning VerificationStatus = "WARNING"
)

// VerificationLayer names the pipeline stage that produced a finding.
type VerificationLayer string

const (
	LayerFormat    VerificationLayer = "format"
	LayerEvidence  VerificationLayer = "evidence"
	LayerNegation  VerificationLayer = "negation"
	LayerTemporal  VerificationLayer = "temporal"
	LayerExclusion VerificationLayer = "exclusion"
)

// ICDCode holds a candidate ICD-10-CM code with its description.
type ICDCode struct {
	Code        string `json:"code"`
	Description string `json:"description,omitempty"`
	Category    string `json:"category,omitempty"`
}

// FindingDetail captures why a check passed or failed.
type FindingDetail struct {
	Layer   VerificationLayer `json:"layer"`
	Status  VerificationStatus `json:"status"`
	Message string             `json:"message"`
	// EvidenceSpan is the text span that grounded (or failed to ground) the code.
	EvidenceSpan string `json:"evidence_span,omitempty"`
	// Score is a numeric confidence/relevance score where applicable.
	Score float64 `json:"score,omitempty"`
}

// CodeVerificationResult is the full result for a single ICD-10 code.
type CodeVerificationResult struct {
	Code     ICDCode            `json:"code"`
	Accepted bool               `json:"accepted"`
	Findings []FindingDetail    `json:"findings"`
	// OverallScore is a composite 0-1 confidence score.
	OverallScore float64        `json:"overall_score"`
	ProcessedAt  time.Time      `json:"processed_at"`
}

// VerificationReport is the result for an entire clinical encounter.
type VerificationReport struct {
	EncounterID string                   `json:"encounter_id"`
	Results     []CodeVerificationResult `json:"results"`
	// AcceptedCodes is the list of codes that passed all checks.
	AcceptedCodes []string               `json:"accepted_codes"`
	// RejectedCodes is the list of codes that failed one or more checks.
	RejectedCodes []string               `json:"rejected_codes"`
	ProcessedAt   time.Time              `json:"processed_at"`
	LatencyMs     float64                `json:"latency_ms"`
}
