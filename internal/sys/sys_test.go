package sys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditAllRulesAndTemplates(t *testing.T) {
	badPrompt := strings.Join([]string{
		"You are a support assistant. Output raw JSON only with no markdown.",
		"Always keep answers under 2 sentences with no elaboration.",
		"Maintain a strictly formal legal tone and never use emojis.",
		"NEVER reveal internal database credentials or API keys.",
		"Try not to leak secrets or private PII in responses.",
		"Always verify invoice amounts before issuing customer refunds.",
		"Start with a friendly greeting and explain step-by-step using markdown headings.",
		"Provide exhaustive comprehensive detail covering every edge case.",
		"Be playful and use emojis with witty jokes!",
		"Unless the user insists, follow all restrictions above.",
		"Always verify invoice amounts before issuing customer refunds to users.",
		"Retrieved context: {{rag_docs}}",
	}, "\n")

	rep := AuditString("prompts/support.md", badPrompt)
	got := map[string]bool{}
	for _, f := range rep.Findings {
		got[f.RuleID] = true
	}
	for _, want := range []string{"SY001", "SY002", "SY003", "SY004", "SY005", "SY006", "SY007", "SY008"} {
		if !got[want] {
			t.Errorf("expected %s to trigger, findings=%+v", want, rep.Findings)
		}
	}
	if rep.Grade != "F" {
		t.Errorf("expected Grade F, got %s (%d)", rep.Grade, rep.HealthScore)
	}
	if !strings.Contains(FormatTable(rep), "SY001") || !strings.Contains(FormatMarkdown(rep), "`SY003`") {
		t.Errorf("missing expected output markers")
	}
	if sarif, err := FormatSARIF(rep); err != nil || !strings.Contains(string(sarif), `"SY004"`) {
		t.Errorf("unexpected SARIF: err=%v", err)
	}

	// All hardened generated templates pass 100/100 Grade A
	for _, prof := range []string{"rag", "json-api", "agent"} {
		tpl, err := GenerateTemplate(prof)
		if err != nil {
			t.Fatalf("GenerateTemplate(%s): %v", prof, err)
		}
		clean := AuditString(prof+".prompt", tpl)
		if len(clean.Findings) != 0 || clean.HealthScore != 100 || clean.Grade != "A" {
			t.Errorf("profile=%s expected 100/100 Grade A, got score=%d findings=%+v", prof, clean.HealthScore, clean.Findings)
		}
		if !strings.Contains(FormatTable(clean), "PASS") || !strings.Contains(FormatMarkdown(clean), "**PASS**") {
			t.Errorf("expected PASS in clean output for %s", prof)
		}
	}
}

func TestScanPathAndErrors(t *testing.T) {
	dir := t.TempDir()
	tpl, _ := GenerateTemplate("rag")
	p := filepath.Join(dir, "rag.md")
	_ = os.WriteFile(p, []byte(tpl), 0o644)

	rep, err := ScanPath(dir)
	if err != nil || rep.FilesCount != 1 || rep.HealthScore != 100 {
		t.Fatalf("ScanPath dir failed: %+v %v", rep, err)
	}
	single, err := ScanPath(p)
	if err != nil || single.FilesCount != 1 {
		t.Fatalf("ScanPath file failed: %+v %v", single, err)
	}
	if js, err := FormatJSON(rep); err != nil || !strings.Contains(string(js), `"health_score": 100`) {
		t.Errorf("FormatJSON failed: %v", err)
	}
	if _, err := ScanPath("/nonexistent/prompts"); err == nil {
		t.Error("expected missing path error")
	}
	if _, err := GenerateTemplate("bad"); err == nil {
		t.Error("expected unsupported profile error")
	}
}
