# medguard

**Language:** Go
**Source:** https://arxiv.org/abs/2512.23743
**Estimated lines:** 5500

## Problem

Healthcare organizations deploying AI-assisted ICD-10 coding face 6-18% hallucination rates from neural models, generating invalid or unsupported codes that cause claim denials, compliance violations, and revenue loss—yet rule-based alternatives lack coverage.

## Solution

MedGuard is a deployable verification engine (Go binary, runs as CLI or HTTP API) that sits between any AI medical coder and its output, enforcing zero Type-I hallucination through a multi-layer neuro-symbolic verification pipeline. It performs format validation, evidence grounding against clinical text, negation detection, temporal consistency checks, and ICD-10 exclusion rule enforcement—while automatically expanding its knowledge base from new clinical documents. Unlike the research prototype, MedGuard is designed for on-premise HIPAA-compliant deployment with sub-100ms per-code verification latency.

## Expected Files

["main.go","cmd/serve.go","cmd/verify.go","cmd/expand.go","internal/engine/pipeline.go","internal/engine/candidate.go","internal/verify/format.go","internal/verify/evidence.go","internal/verify/negation.go","internal/verify/temporal.go","internal/verify/exclusion.go","internal/verify/verify.go","internal/kb/store.go","internal/kb/loader.go","internal/kb/expand.go","internal/kb/icd10_index.go","internal/nlp/tokenizer.go","internal/nlp/embeddings.go","internal/nlp/negation_detector.go","internal/nlp/temporal_parser.go","internal/api/server.go","internal/api/handlers.go","internal/api/middleware.go","internal/config/config.go","internal/metrics/prometheus.go","internal/audit/logger.go","pkg/client/client.go","pkg/types/codes.go","pkg/types/clinical.go","go.mod","go.sum","Dockerfile","Makefile"]

## Research Papers

This product is based on the following research papers. READ these to understand the technique you are implementing:

- 2512.23743


## Reference Implementations

Existing repos that informed this design. STUDY these for prior art and patterns to improve on:

- giancarloerra/SocratiCode
- https://github.com/giancarloerra/SocratiCode
- https://github.com/vidalt/HGS-CVRP
- https://github.com/damienbod/AspNetCoreHybridFlowWithApi
- https://github.com/didi/Unify
- https://github.com/XiongxiaoXu/SST
- https://github.com/berdal84/nodable


## Market Analysis

Revenue cycle management (RCM) companies and hospital IT departments pay $50K-200K/year for coding accuracy tools; the U.S. medical coding market is $20B+ annually with 3-5% of claims denied due to coding errors. MedGuard sells as an on-premise enterprise license or usage-based API to EHR vendors (Epic, Cerner integrations) and RCM firms (Optum, R1 RCM), with an open-core model where the verification engine is open-source but the auto-expanding KB, audit logging, and EHR connectors are paid. The moat is the formally-guaranteed zero-hallucination property combined with sub-100ms latency—no competitor offers both safety guarantees and production-grade speed as a single deployable binary.
