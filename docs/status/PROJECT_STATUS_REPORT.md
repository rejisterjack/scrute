# Scrute project status

2026-12-30 · dev · baseline `5ddd82a`

## 1. Project overview

| Area | Implementation |
| --- | --- |
| Product | Git diff review CLI with opt-in pre-push hook and static guide |
| Runtime and dependencies | Go 1.27.4 minimum, Cobra commands, go-git tree access, yaml.v3 settings and Anthropic and OpenAI Go clients |
| Entry points | main.go → internal/cli/cli.go |

## 2. Folder map

- internal/gitdiff reads staged or committed changes. internal/hook owns the optional hook.
- internal/config validates YAML. internal/review packs prompts, validates responses and merges findings.
- internal/provider adapts both model APIs. internal/render formats output. internal/cli and internal/buildinfo handle execution and version metadata.
- site is static documentation. .github/workflows verifies and packages releases.

## 3. Product phases

### Core

- Validate configuration and recursive exclusions
- Select staged changes and commit ranges

### Workflow

- Bound and partition model inputs
- Validate findings against each submitted chunk
- Verify provider selection, output and failure exits
- Review a real push range through the opt-in hook

### Release

- Build distributions and correct provider disclosures
- Restore the public site

## 4. Verification results

- Passed `go mod verify`, `go vet ./...`, `staticcheck ./...`, `actionlint`, `go test -race -count=1 ./...`, `go build .`, `govulncheck ./...`. 53 top-level Go tests passed with no skips. No reachable vulnerabilities reported by govulncheck.
- `golangci-lint run ./...` reported zero issues. `GOBIN=<temporary-bin> go install .` followed by `scrute version` returned scrute dev.
- CLI tests exercised temporary Git histories, hook management, committed ranges versus index, omitted changes, provider failures and both HTTP adapters against local fixtures.
- Chrome verified both local link targets, the favicon and small screens with no horizontal overflow or uncaught errors.
- Cross-compiled the CLI for Darwin, Linux and Windows on amd64 and arm64 with CGO_ENABLED=0. Only the host binary was exercised natively. Browser checks used Chrome at 1440×900, 360×720 and 320×720.
- GoReleaser 2.20.7 passed `goreleaser check` and `goreleaser release --snapshot --skip=publish` in a temporary clone. All six archives passed `shasum -a 256 -c checksums.txt`. The macOS arm64 archive build reported `scrute 0.2.1-SNAPSHOT-7975055`.
- Anonymous HEAD https://github.com/rejisterjack/scrute returned HTTP 200. This verifies repository visibility only.
- `curl -sS -D - -o /dev/null https://scrute.rejisterjack.com/ → HTTP 402, x-vercel-error DEPLOYMENT_DISABLED`

## 5. Feature status

| Feature | Phase | Status | Evidence | What's missing |
| --- | --- | --- | --- | --- |
| Validate configuration and recursive exclusions | Core | ✅ Done | `internal/config/config.go:20`, `internal/config/config_test.go:9` | Local criteria passed |
| Select staged changes and commit ranges | Core | ✅ Done | `internal/gitdiff/gitdiff.go:108`, `internal/gitdiff/gitdiff_test.go:14`, `internal/cli/cli_test.go:182` | Local criteria passed |
| Bound and partition model inputs | Workflow | ✅ Done | `internal/review/budget.go:12`, `internal/review/prompt.go:11`, `internal/review/review_test.go:82` | Local criteria passed |
| Validate findings against each submitted chunk | Workflow | ✅ Done | `internal/review/runner.go:85`, `internal/review/review.go:72`, `internal/review/review_test.go:218` | Local criteria passed |
| Verify provider selection, output and failure exits | Workflow | ✅ Done | `internal/provider/openai/openai_test.go:12`, `internal/provider/anthropic/anthropic_test.go:12`, `internal/render/render_test.go:11`, `internal/cli/cli_test.go:352` | Local criteria passed |
| Review a real push range through the opt-in hook | Workflow | ✅ Done | `internal/hook/hook.go:19`, `internal/hook/hook_test.go:12`, `internal/cli/cli_test.go:435` | Local criteria passed |
| Build distributions and correct provider disclosures | Release | ✅ Done | `go.mod:1`, `.goreleaser.yaml:1`, `site/index.html:1`, `README.md:46` | Local criteria passed |
| Restore the public site | Release | 🛑 Broken | `README.md:19`, `curl -sS -D - -o /dev/null https://scrute.rejisterjack.com/ → HTTP 402, x-vercel-error DEPLOYMENT_DISABLED` | The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check. |

## 6. Completion summary

7 local acceptance groups passed. One public check failed. Counts cover the groups below and do not measure feature completeness by percentage.

## 7. Critical path

Validate configuration and recursive exclusions → Select staged changes and commit ranges → Bound and partition model inputs → Validate findings against each submitted chunk → Verify provider selection, output and failure exits → Review a real push range through the opt-in hook → Build distributions and correct provider disclosures → Restore the public site

**Blocked** — The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check. Restore the static guide and verify release links. Confirm both providers against a throwaway repository with synthetic changes and authorized accounts before promising live review quality.

## 8. Assumptions and limitations

- The tool sends selected diff and context to the chosen provider. Local HTTP fixtures verify the integration contract. Model account access, cost and finding quality require separate evaluation.
- Local tests use synthetic data. No public deployment, registry publication or live provider write was attempted.
- The README and product success criteria define scope. Core, Workflow and Release are dependency groups for this audit. They are not named milestones from the original vision.
