# medguard

## Build & Test
- Build: make build
- Test: make test
- Language: Go

## Instructions
- Read SPEC.md for full requirements
- Implement all functionality described in SPEC.md
- Write real tests that pass
- Run make test before finishing

## Architecture

The library is organised into three layers:

- `pkg/types/` — Public types shared across the whole module. Start here to understand data structures.
- `internal/nlp/` — Low-level clinical NLP primitives (tokeniser, TF-IDF, NegEx detector). No verification logic.
- `internal/verify/` — Five verification checkers (`format`, `evidence`, `negation`, `temporal`, `exclusion`) plus `verify.go`, which is the `Verifier` orchestrator that runs them in order.

Entry point: `verify.New(cfg)` returns a `*Verifier`. Call `VerifyCode(code, noteText, coOccurring, skipLayers)` per candidate ICD-10 code. Aggregate results into a `types.VerificationReport` yourself, or let each call return a `types.CodeVerificationResult`.

Data flow:
```
VerificationRequest
  └─ Verifier.VerifyCode()
       ├─ FormatChecker.Check()       → FindingDetail (short-circuit on FAIL)
       ├─ EvidenceChecker.Check()     → FindingDetail
       ├─ NegationChecker.Check()     → FindingDetail
       ├─ TemporalChecker.Check()     → FindingDetail (WARNING, never FAIL)
       └─ ExclusionChecker.CheckPair()→ FindingDetail
  └─ CodeVerificationResult{Accepted, Findings, OverallScore}
```

## Patterns

- **Error handling**: Checkers never return errors; they return `FindingDetail` with `StatusFail` and a human-readable `Message`.
- **Naming**: Checker types are `<Layer>Checker`; constructors are `New<Layer>Checker(...)`. The orchestrator is `Verifier`.
- **Scoring**: `OverallScore` is the average of per-layer scores. PASS = layer score (or 1.0), WARNING = 0.5, FAIL = 0.
- **Short-circuit**: A format FAIL stops all downstream layers — no evidence/negation/temporal/exclusion checks run.
- **Test patterns**: Tests live alongside source files (`*_test.go`). Use table-driven tests with `note` strings and expected `Accepted` bool / `Status` values.

## Common Tasks

- **Add a verification layer**: Create `internal/verify/<name>.go` with a `<Name>Checker` struct and a `Check()` method returning `types.FindingDetail`. Wire it into `Verifier` in `verify.go`.
- **Change evidence threshold**: Set `Config.EvidenceThreshold` (default 0.10) when calling `verify.New()`, or per-request via `VerificationOptions.EvidenceThreshold`.
- **Add Excludes1 rules**: Append `verify.ExclusionRule` structs to `Config.ExclusionRules`, or edit the built-in slice in `exclusion.go`.
- **Fix a NLP bug**: Look in `internal/nlp/tokenizer.go` (tokenisation, TF-IDF) or `internal/nlp/negation_detector.go` (cue lists, window size).
- **Run tests**: `make test`
