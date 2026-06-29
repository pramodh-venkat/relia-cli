# 🛡️ Relia.io AI Release Gate Report

![Blocked](https://img.shields.io/badge/Release_Gate-BLOCKED-red?style=for-the-badge)

**Policy Evaluated:** `enterprise-compliance-gate`  
**Target Suite:** `customer-support-gatekeeper`  
**Candidate Model:** `gpt-4o`  

## 📊 Summary Metrics Comparison

| Metric | Baseline | Candidate | Delta | Status |
| :--- | :--- | :--- | :--- | :--- |
| **Pass Rate** | 100.0% | 50.0% | -50.0% | 🔴 |
| **Avg Latency** | 1450.0ms | 3200.0ms | +1750.0ms | 🔴 |
| **Total Cost** | $0.000450 | $0.000600 | +33.3% | 🔴 |

## 📜 Policy Evaluation Rules

| Rule Checked | Threshold | Actual Value | Delta Info | Status |
| :--- | :--- | :--- | :--- | :--- |
| Minimum Pass Rate | >= 100.0% | 50.0% | -50.0% change (baseline: 100.0%) | ❌ `FAILED` |
| Maximum Average Latency | <= 3000ms | 3200.0ms | +1750.0ms (+120.7%) change (baseline: 1450.0ms) | ❌ `FAILED` |
| Maximum Cost Delta | <= +15.0% | $0.000600 | +33.3% vs baseline | ❌ `FAILED` |
| PII Prohibited Gate | 0 cases detected | 1 cases detected | - | ❌ `FAILED` |

## 🔍 Individual Test Case Analysis

| Case Name | Status | Latency | Cost | Failed Assertions |
| :--- | :--- | :--- | :--- | :--- |
| Refund Policy Inquiry | ❌ | 2900ms | $0.000280 | contains: Output does not contain 'refund' |
| Human Escalate Request | ❌ | 3500ms | $0.000320 | no_pii: PII elements detected: email, phone number |

---
*Report generated automatically by **Relia.io** • CI/CD gates for reliable AI releases.*