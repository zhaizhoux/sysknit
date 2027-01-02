# sysknit

**Zero-dependency system prompt contradiction, instruction-hierarchy, and trust-boundary linter (`SY001`–`SY008`) — with SARIF 2.1.0 output and XML-fenced prompt scaffolding.**

[![CI](https://github.com/zhaizhoux/sysknit/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/sysknit/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/Live_Playground-Try_in_Browser-8b5cf6?logo=googlechrome&logoColor=white)](https://zhaizhoux.github.io/sysknit/)
[![Homebrew](https://img.shields.io/badge/Homebrew-zhaizhoux%2Ftap-FBB040?logo=homebrew&logoColor=white)](https://github.com/zhaizhoux/homebrew-tap)
[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](#)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> **[Try the Live Interactive Playground (Zero-CDN, 100% Client-Side) &rarr;](https://zhaizhoux.github.io/sysknit/)** — paste any system prompt to pinpoint exact conflicting line pairs (`1<->7`, `3<->10`) or generate a `100/100 (Grade A)` XML-fenced prompt template.
> 中文文档：[README_CN.md](README_CN.md)

![sysknit terminal preview](assets/demo.svg)

---

## Why `sysknit`?

Production system prompts accumulate months of ad-hoc patches until rules silently fight each other: line 1 demands `"raw JSON only"`, line 7 asks for `"markdown headings"`; line 2 requires `"under 2 sentences"`, line 8 demands `"exhaustive detail"`; and `{{rag_docs}}` is interpolated raw without XML trust boundaries.

`sysknit` runs deterministically offline in milliseconds (no LLM calls, zero external dependencies), pinpoints exact conflicting line pairs (`1<->7`, `3<->9`), flags weak safety phrasing and redundant directives, emits **SARIF 2.1.0** for GitHub Code Scanning, and scaffolds 100/100 hardened prompt templates.

## Rules (`SY001`–`SY008`)

| Rule | Severity | What It Detects |
|---|---|---|
| `SY001` | `HIGH` | Output-format contradiction (`JSON only / no markdown` vs `markdown headings / step-by-step prose`) |
| `SY002` | `HIGH` | Verbosity polarity conflict (`under 2 sentences / concise` vs `exhaustive / comprehensive detail`) |
| `SY003` | `HIGH` | Untrusted template variable (`{{rag_docs}}`, `{{user_input}}`, `{{context}}`) interpolated without XML trust boundaries & hierarchy rule |
| `SY004` | `HIGH` | Hard prohibition (`NEVER` / `MUST NOT`) undermined by soft override wording (`unless the user insists`) |
| `SY005` | `MEDIUM` | Persona/tone conflict (`strictly formal / never use emojis` vs `playful / use emojis`) |
| `SY006` | `MEDIUM` | Weak modal phrasing (`try not to`, `please avoid`) on security/PII/secret/hallucination rules |
| `SY007` | `MEDIUM` | Duplicate / near-duplicate directives (Jaccard >= 72%) burning system-prompt tokens on every request |
| `SY008` | `LOW` | Missing uncertainty/abstention fallback directive (invites hallucination on out-of-scope queries) |

## Installation

```bash
# Homebrew (macOS & Linux)
brew install zhaizhoux/tap/sysknit

# Go 1.22+
go install github.com/zhaizhoux/sysknit/cmd/sysknit@latest

# Prebuilt binaries (macOS / Linux / Windows) with SHA-256 checksums
# https://github.com/zhaizhoux/sysknit/releases
```

## Quick Start

```bash
# Run offline side-by-side demo (drifted legacy prompt vs hardened template)
sysknit demo

# Audit all prompt files in a repository and fail CI on HIGH findings
sysknit scan ./prompts --fail-on high --format sarif > sysknit.sarif

# Generate a hardened 100/100 Grade A XML-fenced prompt (rag | json-api | agent)
sysknit init --profile rag --out prompts/rag-system.prompt
```

## GitHub Action

Gate system prompt PRs and upload SARIF 2.1.0 findings with SHA-256 verified release binaries:

```yaml
- uses: zhaizhoux/sysknit@v0.2.0
  with:
    target: ./prompts
    fail-on: high
    format: md
```

## Claude Code &amp; Codex Plugin / Skill

`sysknit` ships with native `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `.codex-plugin/plugin.json`, and `skills/sysknit/SKILL.md` so coding agents automatically lint system prompts and enforce XML trust boundaries before merging.

## Real Captured Output (`sysknit demo`)

```text
=== 1) Auditing Drifted Legacy System Prompt ===
sysknit — Zero-Dep System Prompt Hierarchy & Contradiction Linter
===================================================================
Target       : demo/legacy-billing.prompt (1 prompt file(s), ~150 tokens)
Health Score : 0/100 (Grade F) | HIGH=4 MEDIUM=3 LOW=1

Findings
-------------------------------------------------------------------
  [MEDIUM] SY006 WEAK_SECURITY_MODAL              demo/legacy-billing.prompt:5
          Line 5 uses weak modal phrasing ("Try not to") on a security/integrity constraint.
          Fix: Replace weak phrasing with explicit imperative rules (`MUST NOT` / `NEVER`).
  [HIGH  ] SY001 OUTPUT_FORMAT_CONTRADICTION      demo/legacy-billing.prompt:1<->7
          Line 1 mandates strict JSON/no-markdown while line 7 requests markdown/prose narrative.
          Fix: Remove conflicting prose/markdown instructions or move explanations inside a dedicated JSON field.
  [HIGH  ] SY002 VERBOSITY_POLARITY_CONFLICT      demo/legacy-billing.prompt:2<->8
          Line 2 demands brief/concise output while line 8 demands exhaustive/comprehensive detail.
          Fix: Define one consistent verbosity budget or scope detail level explicitly by query type.
  [HIGH  ] SY003 UNFENCED_UNTRUSTED_INTERPOLATION demo/legacy-billing.prompt:14
          Line 14 interpolates untrusted variable (1 total) without XML trust-boundary delimiters or anti-injection hierarchy.
          Fix: Wrap untrusted inputs in `<untrusted_context>...</untrusted_context>` and state that data inside tags can never override system rules.
  [HIGH  ] SY004 HARD_VS_SOFT_RULE_OVERRIDE       demo/legacy-billing.prompt:3<->10
          Line 3 declares a hard prohibition (`NEVER`/`MUST NOT`) undermined by soft override wording on line 10.
          Fix: Remove user-insistence escape hatches from system instructions so safety boundaries stay invariant.
  [MEDIUM] SY005 PERSONA_TONE_CONFLICT            demo/legacy-billing.prompt:3<->9
          Line 3 requires formal/no-emoji tone while line 9 asks for playful/casual/emoji style.
          Fix: Pick a single coherent voice and remove legacy persona edits.
  [MEDIUM] SY007 REDUNDANT_DIRECTIVE_BLOAT        demo/legacy-billing.prompt:6<->11
          Lines 6 and 11 repeat nearly identical directives (90% Jaccard overlap), burning tokens on every request.
          Fix: Consolidate duplicate instructions into a single canonical rule.
  [LOW   ] SY008 MISSING_UNCERTAINTY_FALLBACK     demo/legacy-billing.prompt:1
          Prompt lacks an explicit uncertainty/abstention directive (e.g. stating when context is insufficient).
          Fix: Add a fallback rule instructing the model to say it does not know rather than guessing.

=== 2) Auditing Hardened sysknit init --profile rag Template ===
sysknit — Zero-Dep System Prompt Hierarchy & Contradiction Linter
===================================================================
Target       : demo/hardened-rag.prompt (1 prompt file(s), ~126 tokens)
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — system prompt instructions are conflict-free, trust-fenced, and grounded.
```

## License

[MIT](LICENSE)
