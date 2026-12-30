# Contributing to `sysknit`

1. Keep `go.mod` strictly Go 1.22+ standard library only.
2. Verify all formatting, vet, race tests, and smoke tests locally:
   ```bash
   gofmt -l .
   go vet ./...
   go test -count=1 -race -cover ./...
   ./scripts/smoke.sh
   ```
