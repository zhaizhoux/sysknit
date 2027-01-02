---
name: sysknit
description: Audit system prompt files (.prompt, .md, .txt) for contradictory instructions (SY001 format, SY002 verbosity, SY004 hard-vs-soft overrides, SY005 tone), unfenced untrusted RAG/user template variables (SY003), weak security modals (SY006), redundant directives (SY007), and missing uncertainty fallbacks (SY008), plus scaffold 100/100 hardened XML-fenced templates.
---

# sysknit — System Prompt Contradiction & Trust-Boundary Skill

Use `sysknit` whenever editing or reviewing LLM system prompts, agent instructions, or RAG prompt templates.

## Core Commands

```bash
# Audit prompts and fail CI on HIGH findings
sysknit scan ./prompts --fail-on high --format md

# Emit GitHub Code Scanning SARIF 2.1.0
sysknit scan ./prompts --format sarif > sysknit.sarif

# Scaffold a 100/100 Grade A XML-fenced template (rag | json-api | agent)
sysknit init --profile rag --out prompts/rag-system.prompt
```

## Hardening Workflow

1. Run `sysknit scan <path>` to pinpoint exact conflicting line pairs (e.g. `1<->7`, `3<->10`).
2. Resolve all `HIGH` conflicts:
   - `SY001` / `SY002`: establish a single unambiguous output format & verbosity budget.
   - `SY003`: wrap untrusted interpolations (`{{rag_docs}}`, `{{user_input}}`, `{{context}}`) inside `<untrusted_context>...</untrusted_context>` with an explicit anti-injection hierarchy rule.
   - `SY004`: remove soft escape hatches (`unless the user insists`) that undermine `NEVER`/`MUST NOT` rules.
3. Replace weak modals (`SY006`), deduplicate directives (`SY007`), and add an abstention fallback (`SY008`).
4. Re-run `sysknit scan` to confirm `100/100 (Grade A)`.
