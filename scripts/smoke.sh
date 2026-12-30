#!/usr/bin/env bash
set -euo pipefail

TMPDIR_SMOKE="$(mktemp -d)"
trap 'rm -rf "$TMPDIR_SMOKE"' EXIT

go build -o "$TMPDIR_SMOKE/sysknit" ./cmd/sysknit

"$TMPDIR_SMOKE/sysknit" version | grep -q "sysknit 0.1.0"
"$TMPDIR_SMOKE/sysknit" demo > "$TMPDIR_SMOKE/demo.txt"
grep -q "SY001" "$TMPDIR_SMOKE/demo.txt"
grep -q "100/100 (Grade A)" "$TMPDIR_SMOKE/demo.txt"

"$TMPDIR_SMOKE/sysknit" init --profile rag --out "$TMPDIR_SMOKE/rag.prompt"
"$TMPDIR_SMOKE/sysknit" scan "$TMPDIR_SMOKE/rag.prompt" --fail-on low | grep -q "Grade A"

cat > "$TMPDIR_SMOKE/conflict.prompt" <<'EOF'
Output raw JSON only with no markdown.
Start with a friendly greeting and use markdown headings.
Context: {{rag_docs}}
EOF

set +e
"$TMPDIR_SMOKE/sysknit" scan "$TMPDIR_SMOKE/conflict.prompt" --format sarif --fail-on high > "$TMPDIR_SMOKE/out.sarif"
RC=$?
set -e
if [ "$RC" -ne 1 ]; then
  echo "Expected exit code 1 on HIGH findings, got $RC" >&2
  exit 1
fi
grep -q '"SY003"' "$TMPDIR_SMOKE/out.sarif"

echo "SMOKE_OK"
