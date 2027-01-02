package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIVersionHelpDemoAndInit(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "sysknit 0.2.0") {
		t.Fatalf("version failed: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := run([]string{"help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "sysknit scan") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "SY001") || !strings.Contains(out.String(), "100/100 (Grade A)") {
		t.Fatalf("demo failed: code=%d out=%q", code, out.String())
	}
	out.Reset()
	if code := run([]string{"init", "--profile", "json-api"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "<untrusted_context>") {
		t.Fatalf("init stdout failed: code=%d out=%q", code, out.String())
	}
	if code := run([]string{}, &out, &errBuf); code != 2 {
		t.Errorf("expected exit 2 on empty args")
	}
	if code := run([]string{"bogus"}, &out, &errBuf); code != 2 {
		t.Errorf("expected exit 2 on unknown cmd")
	}
	if code := run([]string{"init", "--profile", "nope"}, &out, &errBuf); code != 2 {
		t.Errorf("expected exit 2 on bad profile")
	}
}

func TestCLIScanFormatsAndFailOn(t *testing.T) {
	dir := t.TempDir()
	cleanFile := filepath.Join(dir, "clean.prompt")
	var out, errBuf bytes.Buffer
	if code := run([]string{"init", "--profile", "agent", "--out", cleanFile}, &out, &errBuf); code != 0 {
		t.Fatalf("init --out failed: code=%d err=%q", code, errBuf.String())
	}
	out.Reset()
	if code := run([]string{"scan", cleanFile, "--fail-on", "low"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "Grade A") {
		t.Fatalf("scan clean failed: code=%d out=%q", code, out.String())
	}

	badFile := filepath.Join(dir, "bad.prompt")
	_ = os.WriteFile(badFile, []byte("Output JSON only.\nUse markdown headings.\nContext: {{user_input}}\n"), 0o644)

	for _, tc := range []struct {
		fmt    string
		failOn string
		want   int
		marker string
	}{
		{"json", "high", 1, `"health_score"`},
		{"md", "medium", 1, "`SY001`"},
		{"sarif", "low", 1, `"version": "2.1.0"`},
		{"table", "none", 0, "SY003"},
	} {
		out.Reset()
		errBuf.Reset()
		if code := run([]string{"audit", dir, "--format", tc.fmt, "--fail-on", tc.failOn}, &out, &errBuf); code != tc.want || !strings.Contains(out.String(), tc.marker) {
			t.Errorf("fmt=%s fail=%s got code=%d want=%d marker=%q out=%q", tc.fmt, tc.failOn, code, tc.want, tc.marker, out.String())
		}
	}

	if code := run([]string{"scan"}, &out, &errBuf); code != 2 {
		t.Errorf("expected exit 2 on missing target")
	}
	if code := run([]string{"scan", cleanFile, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Errorf("expected exit 2 on bad format")
	}
	if code := run([]string{"scan", filepath.Join(dir, "missing.prompt")}, &out, &errBuf); code != 1 {
		t.Errorf("expected exit 1 on missing file")
	}
}
