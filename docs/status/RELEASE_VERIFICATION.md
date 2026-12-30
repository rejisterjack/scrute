# Scrute release verification

2026-12-30 · dev · baseline `5ddd82a`

**Public release blocked.** The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check.

## Local checks and public probe

- Passed `go mod verify`, `go vet ./...`, `staticcheck ./...`, `actionlint`, `go test -race -count=1 ./...`, `go build .`, `govulncheck ./...`. 53 top-level Go tests passed with no skips. No reachable vulnerabilities reported by govulncheck.
- `golangci-lint run ./...` reported zero issues. `GOBIN=<temporary-bin> go install .` followed by `scrute version` returned scrute dev.
- CLI tests exercised temporary Git histories, hook management, committed ranges versus index, omitted changes, provider failures and both HTTP adapters against local fixtures.
- Chrome verified both local link targets, the favicon and small screens with no horizontal overflow or uncaught errors.
- Cross-compiled the CLI for Darwin, Linux and Windows on amd64 and arm64 with CGO_ENABLED=0. Only the host binary was exercised natively. Browser checks used Chrome at 1440×900, 360×720 and 320×720.
- GoReleaser 2.20.7 passed `goreleaser check` and `goreleaser release --snapshot --skip=publish` in a temporary clone. All six archives passed `shasum -a 256 -c checksums.txt`. The macOS arm64 archive build reported `scrute 0.2.1-SNAPSHOT-7975055`.
- Anonymous HEAD https://github.com/rejisterjack/scrute returned HTTP 200. This verifies repository visibility only.
- `curl -sS -D - -o /dev/null https://scrute.rejisterjack.com/ → HTTP 402, x-vercel-error DEPLOYMENT_DISABLED`

## Outstanding acceptance

Restore the static guide and verify release links. Confirm both providers against a throwaway repository with synthetic changes and authorized accounts before promising live review quality.

- The tool sends selected diff and context to the chosen provider. Local HTTP fixtures verify the integration contract. Model account access, cost and finding quality require separate evaluation.
- Local tests use synthetic data. No public deployment, registry publication or live provider write was attempted.
- The README and product success criteria define scope. Core, Workflow and Release are dependency groups for this audit. They are not named milestones from the original vision.

[Feature evidence](PROJECT_STATUS_REPORT.md) · [Task list](IMPLEMENTATION_PLAN.md)

## Latest release evidence

[Production readiness](PRODUCTION_READINESS.md) · [Feature matrix](FEATURE_TEST_MATRIX.md) · [Release checklist](RELEASE_CHECKLIST.md)
