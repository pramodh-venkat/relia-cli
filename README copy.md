# 🛡️ Relia.io — CI/CD Gates & Trace Harvesting for Reliable AI Releases

> **Relia** is an enterprise-grade, high-performance command-line tool written in Go that runs declarative LLM test suites in CI/CD, enforces multi-dimensional safety boundaries (**Release Gates**), and automatically harvests production logs to generate regression test suites (**Trace-to-Test Loop**).

[![Go Version](https://img.shields.io/github/go-mod/go-version/relia-io/relia?color=blue)](https://golang.org)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen)](https://github.com/relia-io/relia)
[![Release Gate](https://img.shields.io/badge/Release_Gate-Enforced-success)](https://github.com/relia-io/relia)

---

## 💡 Why Relia? (The Problem vs. The Solution)

Existing LLM evaluation frameworks stop at: **"Here are your test results."**

But in an enterprise setting, Engineering Directors and DevOps leads need to answer a harder question: **"Should this LLM prompt change or model upgrade be allowed to merge into production?"**

Relia moves up the value chain from basic assertion testing to **Release Governance**. It treats AI model updates like container builds—allowing you to define a declarative policy for what constitutes an acceptable deployment. 

```
                                 POLICIES
                         (Pass rate, Latency, Cost)
                                    │
                                    ▼
┌──────────────┐          ┌───────────────────┐          ┌──────────────┐
│  Baseline    ├─────────►│  RELIA GO CLI     │◄─────────┤   Candidate  │
│  (Production)│          │  (Release Gate)   │          │  (Pull Req)  │
└──────────────┘          └─────────┬─────────┘          └──────────────┘
                                    │
                        ┌───────────┴───────────┐
                        ▼                       ▼
                ✅ ALLOW RELEASE        ❌ BLOCK RELEASE
                (System Exit 0)         (System Exit 1)
```

---

## ✨ Features (The Relia Moat)

### 1. 🏎️ Abstracted Concurrency Engine
Written in native Go, utilizing goroutines and waitgroups to multiplex parallel evaluations over a decoupled `Provider` interface (supporting OpenAI, Gemini, Claude, and local gateways).

### 2. 🧠 Advanced Assertion Engine
Supports nine distinct assertion checks out-of-the-box:
*   `contains` / `not_contains`: Basic heuristic substring checking.
*   `max_latency`: Performance verification.
*   `no_pii`: Built-in zero-leak regex scans for phone numbers, credit cards, and email addresses.
*   `regex`: Regular expression matches.
*   `json_schema`: Standard JSON structure validation and key-existence checks.
*   `semantic_similarity` **(Moat):** High-dimensional **Cosine Similarity** calculated natively in Go from vector space embeddings (`text-embedding-3-small`).
*   `groundedness` **(RAG Moat):** An **LLM-as-a-Judge** evaluator checking that actual completions are fully grounded in the provided RAG `context` string.
*   `llm_judge` **(Rubric Moat):** An **LLM-as-a-Judge** auditor rating outputs against arbitrary, qualitative grading rubrics.

### 🔄 3. Trace-to-Test Loop (The Ultimate Moat)
Relia converts production logs/traces into defensive test suites automatically:
*   `relia ingest --traces logs.jsonl` reads raw transaction traces.
*   Runs statistical heuristics to spot **anomalies** (slow queries `latency_ms > 2500` or high-risk prompts containing keywords like "refund").
*   Constructs **Regression Test Cases** in YAML, automatically pinning the historical output using high-fidelity `semantic_similarity`, setting a 20% safety ceiling for `max_latency`, and appending security `no_pii` guards.
*   Merges and deduplicates newly harvested cases cleanly into `relia-test.yaml`.

---

## 🏗️ Architecture Design (High-Signal Resume Highlights)

- **Separation of Concerns:** Rigidly decoupled layers across `/internal/config` (parsing & validation), `/internal/provider` (vendor drivers), `/internal/harvester` (ingestion & merging), `/internal/policy` (gate decisions), and `/internal/reporter` (CLI formatting).
- **Embedded Mathematical Algorithms:** Cosine Similarity vector metrics written natively in Go, proving low-level algorithmic capabilities.
- **Zero-Dependency CLI:** Compiles into a single binary, running instantly inside standard GitHub Actions runners with no virtualenv or node_modules overhead.

---

## 🚀 Walkthrough

### 1. Bootstrap Workspace
Initialize templates (`relia-test.yaml`, `relia-policy.yaml`, and `.github/workflows/relia-gate.yml`):
```bash
./relia init
```

### 2. Run Evaluations
Run your LLM test suite against the target model:
```bash
export OPENAI_API_KEY="your-key-here"
./relia test --config relia-test.yaml --output candidate-run.json
```

### 3. Evaluate Gating Boundaries
Compare the candidate run against a production baseline to block or allow merges:
```bash
./relia gate \
  --baseline relia-baseline.json \
  --candidate candidate-run.json \
  --policy relia-policy.yaml \
  --markdown pr-comment.md
```

### 4. Promote Baseline
Mark a successful candidate run as the official production comparison baseline:
```bash
./relia baseline promote --candidate candidate-run.json --baseline relia-baseline.json
```

### 5. Ingest Production Traces
Harvest regression test cases from logs to prevent future model drift:
```bash
./relia ingest --traces traces.jsonl --target relia-test.yaml
```

#### Ingestion Output:
```text
Analyzing production logs from traces.jsonl...
Analyzed 1 production traces.
Merging harvested cases into relia-test.yaml...

✨ Successful Ingestion Pipeline Run!
  - New Regression Tests Created: 1
  - Active Test Suite Path:      relia-test.yaml
```

---

## 🧪 Testing

Relia values high-integrity validation. To run the full unit test suite:
```bash
go test -v ./...
```

---

*Relia was built with high software engineering standards. Perfect as a resume asset or starting point for open-source AI platform pipelines.*
