package sys

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatTable renders a concise terminal system-prompt conflict & hierarchy report.
func FormatTable(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "sysknit — Zero-Dep System Prompt Hierarchy & Contradiction Linter\n")
	fmt.Fprintf(&b, "===================================================================\n")
	fmt.Fprintf(&b, "Target       : %s (%d prompt file(s), ~%d tokens)\n", r.Target, r.FilesCount, r.TotalTokens)
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — system prompt instructions are conflict-free, trust-fenced, and grounded.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n-------------------------------------------------------------------\n")
	for _, f := range r.Findings {
		loc := fmt.Sprintf("%s:%d", f.File, f.Line)
		if f.OtherLine > 0 {
			loc = fmt.Sprintf("%s:%d<->%d", f.File, f.Line, f.OtherLine)
		}
		fmt.Fprintf(&b, "  [%-6s] %-5s %-32s %s\n", f.Severity, f.RuleID, f.Kind, loc)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a PR-ready Markdown report.
func FormatMarkdown(r *AuditReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## sysknit System Prompt Audit — `%s`\n\n", r.Target)
	fmt.Fprintf(&b, "**Health Score:** `%d/100 (Grade %s)` | **Files:** `%d` | **Est. Tokens:** `%d`\n\n",
		r.HealthScore, r.Grade, r.FilesCount, r.TotalTokens)
	if len(r.Findings) == 0 {
		b.WriteString("> **PASS** — No instruction contradictions or trust-boundary gaps detected.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Location | Detail |\n|---|---|---|---|\n")
	for _, f := range r.Findings {
		loc := fmt.Sprintf("%s:%d", f.File, f.Line)
		if f.OtherLine > 0 {
			loc = fmt.Sprintf("%s:%d↔%d", f.File, f.Line, f.OtherLine)
		}
		fmt.Fprintf(&b, "| `%s` | **%s** | `%s` | %s |\n", f.RuleID, f.Severity, loc, f.Detail)
	}
	return b.String()
}

// FormatSARIF renders SARIF 2.1.0 JSON for GitHub Code Scanning.
func FormatSARIF(r *AuditReport) ([]byte, error) {
	results := make([]map[string]any, 0, len(r.Findings))
	for _, f := range r.Findings {
		level := "note"
		switch f.Severity {
		case "HIGH":
			level = "error"
		case "MEDIUM":
			level = "warning"
		}
		line := f.Line
		if line <= 0 {
			line = 1
		}
		results = append(results, map[string]any{
			"ruleId":  f.RuleID,
			"level":   level,
			"message": map[string]any{"text": fmt.Sprintf("[%s] %s Fix: %s", f.Kind, f.Detail, f.Suggestion)},
			"locations": []map[string]any{{
				"physicalLocation": map[string]any{
					"artifactLocation": map[string]any{"uri": f.File},
					"region":           map[string]any{"startLine": line},
				},
			}},
		})
	}
	sarif := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []map[string]any{{
			"tool": map[string]any{
				"driver": map[string]any{
					"name":    "sysknit",
					"version": "0.1.0",
				},
			},
			"results": results,
		}},
	}
	return json.MarshalIndent(sarif, "", "  ")
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
