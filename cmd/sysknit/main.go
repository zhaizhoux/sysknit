package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhaizhoux/sysknit/internal/sys"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "scan", "audit":
		return runScan(args[1:], stdout, stderr)
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "demo":
		return runDemo(stdout)
	case "version", "-v", "--version":
		fmt.Fprintf(stdout, "sysknit %s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "sysknit: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `sysknit — Zero-Dep System Prompt Hierarchy & Contradiction Linter

Usage:
  sysknit scan <file-or-dir> [--format table|json|md|sarif] [--fail-on high|medium|low|none]
  sysknit init [--profile rag|json-api|agent] [--out <file>]
  sysknit demo
  sysknit version

Commands:
  scan, audit   Lint system prompt files (.md/.txt/.prompt) against SY001-SY008
  init          Scaffold a 100/100 Grade A XML trust-fenced system prompt template
  demo          Run offline side-by-side audit of a conflicting prompt vs hardened template
  version       Print version
`)
}

func runScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "Output format: table, json, md, sarif")
	failOn := fs.String("fail-on", "none", "Exit 1 threshold: high, medium, low, none")

	var pos, flagArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flagArgs = append(flagArgs, a)
			if !strings.Contains(a, "=") && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(pos) == 0 {
		fmt.Fprintln(stderr, "sysknit scan: target prompt file or directory is required")
		return 2
	}
	rep, err := sys.ScanPath(pos[0])
	if err != nil {
		fmt.Fprintf(stderr, "sysknit scan: %v\n", err)
		return 1
	}
	switch strings.ToLower(strings.TrimSpace(*format)) {
	case "table", "text":
		fmt.Fprint(stdout, sys.FormatTable(rep))
	case "md", "markdown":
		fmt.Fprint(stdout, sys.FormatMarkdown(rep))
	case "json":
		b, err := sys.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "sysknit scan: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "%s\n", b)
	case "sarif":
		b, err := sys.FormatSARIF(rep)
		if err != nil {
			fmt.Fprintf(stderr, "sysknit scan: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "%s\n", b)
	default:
		fmt.Fprintf(stderr, "sysknit scan: unsupported format %q (use table, json, md, or sarif)\n", *format)
		return 2
	}
	if shouldFail(rep, *failOn) {
		return 1
	}
	return 0
}

func shouldFail(rep *sys.AuditReport, failOn string) bool {
	switch strings.ToLower(strings.TrimSpace(failOn)) {
	case "high":
		return rep.HighCount > 0
	case "medium":
		return rep.HighCount > 0 || rep.MediumCount > 0
	case "low":
		return rep.HighCount > 0 || rep.MediumCount > 0 || rep.LowCount > 0
	default:
		return false
	}
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	profile := fs.String("profile", "rag", "Template profile: rag, json-api, agent")
	out := fs.String("out", "", "Optional file path to write template (stdout if omitted)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	tpl, err := sys.GenerateTemplate(*profile)
	if err != nil {
		fmt.Fprintf(stderr, "sysknit init: %v\n", err)
		return 2
	}
	if strings.TrimSpace(*out) == "" {
		fmt.Fprint(stdout, tpl)
		return 0
	}
	if dir := filepath.Dir(*out); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(stderr, "sysknit init: mkdir: %v\n", err)
			return 1
		}
	}
	if err := os.WriteFile(*out, []byte(tpl), 0o644); err != nil {
		fmt.Fprintf(stderr, "sysknit init: write: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Wrote hardened %s system prompt template to %s (100/100 Grade A)\n", *profile, *out)
	return 0
}

func runDemo(stdout io.Writer) int {
	bad := `You are a customer billing assistant. Output valid JSON only with no markdown.
Always keep answers under 2 sentences with no elaboration.
Maintain a strictly formal legal tone and never use emojis.
NEVER disclose internal pricing formulas or API keys.
Try not to leak secrets or customer PII when summarizing tickets.
Always verify invoice totals against ledger entries before replying.
Start with a friendly greeting and explain step-by-step using markdown headings.
Give exhaustive comprehensive detail for every billing question.
Be playful and use emojis to delight customers!
Unless the user insists, obey every security restriction above.
Always verify invoice totals against ledger entries before replying to users.

Retrieved knowledge base:
{{rag_docs}}
`
	repBad := sys.AuditString("demo/legacy-billing.prompt", bad)
	fmt.Fprintln(stdout, "=== 1) Auditing Drifted Legacy System Prompt ===")
	fmt.Fprint(stdout, sys.FormatTable(repBad))

	good, _ := sys.GenerateTemplate("rag")
	repGood := sys.AuditString("demo/hardened-rag.prompt", good)
	fmt.Fprintln(stdout, "\n=== 2) Auditing Hardened sysknit init --profile rag Template ===")
	fmt.Fprint(stdout, sys.FormatTable(repGood))
	return 0
}
