# medguard

## Overview

MedGuard is a Go library that verifies AI-generated ICD-10-CM medical codes against clinical notes before they reach a billing system. It targets healthcare organizations, EHR vendors, and RCM firms that deploy AI-assisted coders and need a formally-guaranteed zero Type-I hallucination property with sub-100ms per-code latency. The five-layer pipeline — format validation, evidence grounding, negation detection, temporal consistency, and Excludes1 rule enforcement — can be embedded directly in any Go service or called per-code with a single function.

## Quick Start

```
make build
make test
```

The library has no binary entrypoint. Import it in your own Go program:

```go
import (
    "github.com/timholm/medguard/internal/verify"
    "github.com/timholm/medguard/pkg/types"
)

v := verify.New(verify.DefaultConfig())
result := v.VerifyCode(
    types.ICDCode{Code: "J18.9", Description: "Pneumonia, unspecified"},
    noteText,
    allCandidateCodes,
    nil,
)
```

## Key Files

| File | Description |
|------|-------------|
| `pkg/types/codes.go` | Core types: `VerificationStatus`, `VerificationLayer`, `ICDCode`, `FindingDetail`, `CodeVerificationResult`, `VerificationReport` |
| `pkg/types/clinical.go` | Request types: `ClinicalNote`, `VerificationRequest`, `VerificationOptions` |
| `internal/nlp/tokenizer.go` | Clinical text utilities: tokenization, bigrams, stop-word removal, TF-IDF, cosine similarity |
| `internal/nlp/negation_detector.go` | NegEx-style negation detection with sliding token window |
| `internal/verify/format.go` | ICD-10-CM regex format validation (`[A-Z][0-9][0-9A-Z](\.[0-9A-Z]{1,4})?`) |
| `internal/verify/evidence.go` | TF-IDF cosine similarity evidence grounding; `DefaultEvidenceThreshold = 0.10` |
| `internal/verify/negation.go` | Negation pipeline layer — delegates to `NegationDetector` |
| `internal/verify/temporal.go` | Temporal consistency — returns WARNING when acute code has only historical context |
| `internal/verify/exclusion.go` | Enforces ICD-10 Excludes1 rules for co-occurring code pairs |
| `internal/verify/verify.go` | `Verifier` orchestrator: runs layers in order, short-circuits on format FAIL, computes `OverallScore` |
| `go.mod` | Module `github.com/timholm/medguard`, Go 1.22 |
| `Makefile` | `make build` → `bin/medguard`; `make test` → `go test ./...` |

## How to Extend

**Add a new verification layer:**
1. Create `internal/verify/<name>.go` with a `<Name>Checker` struct.
2. Implement a `Check(code types.ICDCode, noteText string) types.FindingDetail` method.
3. Add the checker as a field on `Verifier` in `verify.go`.
4. Wire it into `VerifyCode()` between the appropriate existing layers.
5. Add the layer constant to `pkg/types/codes.go` (`VerificationLayer`).

**Add Excludes1 rules:**
- Edit the built-in slice in `internal/verify/exclusion.go`, or supply custom rules via `Config.ExclusionRules`.

**Tune evidence sensitivity:**
- Adjust `Config.EvidenceThreshold` (float64, default 0.10) or `Config.NegationWindowTokens` (int, default 12).

**Extend NLP primitives:**
- Add functions to `internal/nlp/tokenizer.go` (tokenization/TF-IDF) or extend cue lists in `internal/nlp/negation_detector.go`.

Follow the existing patterns: checkers never return errors (embed failure reason in `FindingDetail.Message`), and always return exactly one `FindingDetail` per `Check()` call.

## Testing

Run the full test suite:

```
make test
```

This runs `go test ./...` across all packages.

**Adding tests:**
- Place `*_test.go` files alongside the source file under test.
- Use table-driven tests: define a slice of `{note, code, wantAccepted, wantStatus}` structs and range over them.
- For `Verifier` integration tests, construct a verifier with `verify.New(verify.DefaultConfig())` and call `VerifyCode()`.
- For checker unit tests, instantiate the individual checker (e.g., `NewFormatChecker()`) directly.
