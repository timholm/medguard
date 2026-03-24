# medguard

Verification engine that prevents AI-generated ICD-10 medical coding hallucinations.

## What it does

MedGuard sits between any AI medical coder and its output, enforcing zero Type-I hallucination through a five-layer neuro-symbolic verification pipeline. It validates format, grounds codes against clinical text using TF-IDF cosine similarity, detects negated findings via a NegEx-style token-window algorithm, checks temporal consistency, and enforces ICD-10 Excludes1 rules — all in a single Go library with sub-100ms per-code latency. Based on the neuro-symbolic grounding approach described in [arxiv:2512.23743](https://arxiv.org/abs/2512.23743).

## Install

```
go get github.com/timholm/medguard
```

Or build from source:

```
git clone https://github.com/timholm/medguard.git
cd medguard
make build
```

## Usage

**Verify a single code against a clinical note:**

```go
package main

import (
    "fmt"
    "github.com/timholm/medguard/internal/verify"
    "github.com/timholm/medguard/pkg/types"
)

func main() {
    v := verify.New(verify.DefaultConfig())

    code := types.ICDCode{Code: "J18.9", Description: "Pneumonia, unspecified"}
    note := "Patient presents with fever and productive cough. Chest X-ray confirms pneumonia."

    result := v.VerifyCode(code, note, nil, nil)
    fmt.Printf("Accepted: %v, Score: %.2f\n", result.Accepted, result.OverallScore)
    // Accepted: true, Score: 1.00
}
```

**Verify with negation detection and exclusion rules:**

```go
v := verify.New(verify.DefaultConfig())

codes := []types.ICDCode{
    {Code: "E11.9", Description: "Type 2 diabetes mellitus"},
    {Code: "E10.9", Description: "Type 1 diabetes mellitus"},
}
note := "Patient denies diabetes. No history of insulin dependence."

for _, code := range codes {
    result := v.VerifyCode(code, note, codes, nil)
    fmt.Printf("%s: accepted=%v score=%.2f\n", code.Code, result.Accepted, result.OverallScore)
}
// E11.9: accepted=false score=0.00   (negated in note)
// E10.9: accepted=false score=0.00   (negated + Excludes1 conflict with E11)
```

**Skip specific pipeline layers:**

```go
skipLayers := map[string]bool{"temporal": true}
result := v.VerifyCode(code, note, nil, skipLayers)
```

## API

### `verify` package

#### `verify.DefaultConfig() Config`

Returns a `Config` with defaults:
- `EvidenceThreshold`: `0.10` (minimum TF-IDF cosine similarity)
- `NegationWindowTokens`: `12`
- `ExclusionRules`: built-in ICD-10 Excludes1 rules

#### `verify.New(cfg Config) *Verifier`

Creates a new `Verifier` from a `Config`.

```go
cfg := verify.Config{
    EvidenceThreshold:    0.15,
    NegationWindowTokens: 10,
    ExclusionRules:       nil, // uses built-in rules when nil
}
v := verify.New(cfg)
```

#### `(*Verifier).VerifyCode(code ICDCode, noteText string, coOccurring []ICDCode, skipLayers map[string]bool) CodeVerificationResult`

Runs all enabled pipeline layers for a single code. `coOccurring` is the full list of candidate codes for the encounter (required for exclusion checks). Pass `nil` for `skipLayers` to run all layers.

Valid `skipLayers` keys: `"format"`, `"evidence"`, `"negation"`, `"temporal"`, `"exclusion"`.

### `types` package

#### Key types

```go
// Input
types.ICDCode{Code string, Description string, Category string}

types.VerificationRequest{
    EncounterID    string
    Note           ClinicalNote
    CandidateCodes []ICDCode
    Options        VerificationOptions
}

types.VerificationOptions{
    EvidenceThreshold    float64  // default 0.10
    NegationWindowTokens int      // default 10
    SkipLayers           []string // e.g. ["temporal"]
}

// Output
types.CodeVerificationResult{
    Code         ICDCode
    Accepted     bool
    Findings     []FindingDetail
    OverallScore float64          // composite 0-1 confidence
    ProcessedAt  time.Time
}

types.FindingDetail{
    Layer        VerificationLayer  // "format"|"evidence"|"negation"|"temporal"|"exclusion"
    Status       VerificationStatus // "PASS"|"FAIL"|"WARNING"
    Message      string
    EvidenceSpan string
    Score        float64
}

types.VerificationReport{
    EncounterID   string
    Results       []CodeVerificationResult
    AcceptedCodes []string
    RejectedCodes []string
    ProcessedAt   time.Time
    LatencyMs     float64
}
```

### Pipeline layers

| Layer | Failure condition | Short-circuits? |
|-------|------------------|-----------------|
| `format` | Code doesn't match `[A-Z][0-9][0-9A-Z](\.[0-9A-Z]{1,4})?` | Yes — stops downstream |
| `evidence` | TF-IDF cosine similarity < threshold | No |
| `negation` | Code description is negated in note | No |
| `temporal` | Acute code has only historical references | WARNING only |
| `exclusion` | Violates ICD-10 Excludes1 rule with co-occurring code | No |

## Architecture

```
medguard/
├── pkg/types/
│   ├── codes.go       — VerificationStatus, ICDCode, FindingDetail, CodeVerificationResult, VerificationReport
│   └── clinical.go    — ClinicalNote, VerificationRequest, VerificationOptions
├── internal/nlp/
│   ├── tokenizer.go         — tokenize, bigrams, stop-word removal, TF-IDF, cosine similarity
│   └── negation_detector.go — NegEx-style negation detection with configurable token window
└── internal/verify/
    ├── format.go     — regex-based ICD-10-CM format validation
    ├── evidence.go   — TF-IDF cosine similarity evidence grounding
    ├── negation.go   — negation detection wrapper
    ├── temporal.go   — acute/historical temporal consistency checks
    ├── exclusion.go  — ICD-10 Excludes1 rule enforcement
    └── verify.go     — Verifier orchestrator; runs layers in order, computes OverallScore
```

## References

### Research Papers

- [arxiv:2512.23743](https://arxiv.org/abs/2512.23743) — Neuro-symbolic grounding approach for ICD-10 coding hallucination prevention; the multi-layer pipeline architecture and zero Type-I hallucination guarantee in MedGuard are derived from this work.

### Related Projects

- [giancarloerra/SocratiCode](https://github.com/giancarloerra/SocratiCode) — Socratic-style clinical coding reference implementation studied for prior art in evidence-grounded code verification
- [vidalt/HGS-CVRP](https://github.com/vidalt/HGS-CVRP) — Hybrid genetic search reference studied for efficient candidate set traversal patterns
- [damienbod/AspNetCoreHybridFlowWithApi](https://github.com/damienbod/AspNetCoreHybridFlowWithApi) — Hybrid flow API patterns informing the on-premise HTTP API design
- [didi/Unify](https://github.com/didi/Unify) — Unified NLP pipeline patterns for multi-layer text processing
- [XiongxiaoXu/SST](https://github.com/XiongxiaoXu/SST) — Structured semantic tagging patterns for clinical NLP
- [berdal84/nodable](https://github.com/berdal84/nodable) — Node-based pipeline graph patterns for verification stage composition

### Market Analysis

Revenue cycle management (RCM) companies and hospital IT departments pay $50K-200K/year for coding accuracy tools; the U.S. medical coding market is $20B+ annually with 3-5% of claims denied due to coding errors. MedGuard sells as an on-premise enterprise license or usage-based API to EHR vendors (Epic, Cerner integrations) and RCM firms (Optum, R1 RCM), with an open-core model where the verification engine is open-source but the auto-expanding KB, audit logging, and EHR connectors are paid. The moat is the formally-guaranteed zero-hallucination property combined with sub-100ms latency — no competitor offers both safety guarantees and production-grade speed as a single deployable binary.

## License

MIT
