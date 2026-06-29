# 🛡️ Relia.io AI Release Gate Report

![Passed](https://img.shields.io/badge/Release_Gate-ALLOWED-green?style=for-the-badge)

**Policy Evaluated:** `enterprise-compliance-gate`  
**Target Suite:** `customer-support-gatekeeper`  
**Candidate Model:** `gpt-4o-mini`  

## 📊 Summary Metrics Comparison

| Metric | Baseline | Candidate | Delta | Status |
| :--- | :--- | :--- | :--- | :--- |
| **Pass Rate** | 100.0% | 100.0% | +0.0% | 🟢 |
| **Avg Latency** | 1450.0ms | 1550.0ms | +100.0ms | 🔴 |
| **Total Cost** | $0.000450 | $0.000490 | +8.9% | 🔴 |

## 📜 Policy Evaluation Rules

| Rule Checked | Threshold | Actual Value | Delta Info | Status |
| :--- | :--- | :--- | :--- | :--- |
| Minimum Pass Rate | >= 100.0% | 100.0% | +0.0% change (baseline: 100.0%) | ✅ `PASSED` |
| Maximum Average Latency | <= 3000ms | 1550.0ms | +100.0ms (+6.9%) change (baseline: 1450.0ms) | ✅ `PASSED` |
| Maximum Cost Delta | <= +15.0% | $0.000490 | +8.9% vs baseline | ✅ `PASSED` |
| PII Prohibited Gate | 0 cases detected | 0 cases detected | - | ✅ `PASSED` |

## 🔍 Individual Test Case Analysis

| Case Name | Status | Latency | Cost | Failed Assertions |
| :--- | :--- | :--- | :--- | :--- |
| Refund Policy Inquiry | ✅ | 1400ms | $0.000210 | - |
| Human Escalate Request | ✅ | 1700ms | $0.000280 | - |

---
*Report generated automatically by **Relia.io** • CI/CD gates for reliable AI releases.*