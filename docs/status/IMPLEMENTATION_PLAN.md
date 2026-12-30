# Scrute implementation plan

2026-12-30 · dev · baseline `5ddd82a`

8 tasks · Core 2, Workflow 4, Release 2 · M 7, S 1

CLI 2, Git 2, Review 2, Packaging 1, Hosting 1

Every local task shares this verification gate. Pass `go mod verify`, `go vet ./...`, `staticcheck ./...`, `actionlint`, `go test -race -count=1 ./...`, `go build .`, `govulncheck ./...`.


## Core

### scrute-01 · Validate configuration and recursive exclusions

CLI · fix · M · Dependencies none

`internal/config/config.go`, `internal/config/config_test.go`

- [x] Reject unknown settings and invalid globs. Match recursive patterns at zero and multiple directory levels.

### scrute-02 · Select staged changes and commit ranges

Git · feature · M · Dependencies none

`internal/gitdiff/gitdiff.go`, `internal/gitdiff/gitdiff_test.go`, `internal/cli/cli_test.go`

- [x] Distinguish committed ranges from unrelated index changes and account for binary files.

## Workflow

### scrute-03 · Bound and partition model inputs

Review · fix · M · Dependencies scrute-01, scrute-02

`internal/review/budget.go`, `internal/review/prompt.go`, `internal/review/review_test.go`

- [x] Apply exclusions before submission. Respect the diff budget and report omitted files.

### scrute-04 · Validate findings against each submitted chunk

Review · fix · M · Dependencies scrute-03

`internal/review/runner.go`, `internal/review/review.go`, `internal/review/review_test.go`

- [x] Require an issues array and line fields, reject unknown file and line references, retry once and withhold invalid model output.

### scrute-05 · Verify provider selection, output and failure exits

CLI · test · M · Dependencies scrute-04

`internal/provider/openai/openai_test.go`, `internal/provider/anthropic/anthropic_test.go`, `internal/render/render_test.go`, `internal/cli/cli_test.go`

- [x] Check severity thresholds, summaries and provider errors against local stubs for both adapters.

### scrute-06 · Review a real push range through the opt-in hook

Git · test · M · Dependencies scrute-02, scrute-05

`internal/hook/hook.go`, `internal/hook/hook_test.go`, `internal/cli/cli_test.go`

- [x] Run the hook against branch updates in a temporary Git repository. Preserve unrelated hooks during uninstall.

## Release

### scrute-07 · Build distributions and correct provider disclosures

Packaging · fix · S · Dependencies scrute-05, scrute-06

`go.mod`, `.goreleaser.yaml`, `site/index.html`, `README.md`

- [x] Build all six binaries and state which content reaches providers. Use a valid Go panic example.

### scrute-08 · Restore the public site

Hosting · infra · M · Dependencies scrute-01, scrute-02, scrute-03, scrute-04, scrute-05, scrute-06, scrute-07

`README.md`

- [ ] Restore the static guide and verify release links. Confirm both providers against a throwaway repository with synthetic changes and authorized accounts before promising live review quality.

## Master ordered task list

1. CLI · Validate configuration and recursive exclusions · `internal/config/config.go`, `internal/config/config_test.go` · Depends on none · Reject unknown settings and invalid globs. Match recursive patterns at zero and multiple directory levels.
2. Git · Select staged changes and commit ranges · `internal/gitdiff/gitdiff.go`, `internal/gitdiff/gitdiff_test.go`, `internal/cli/cli_test.go` · Depends on none · Distinguish committed ranges from unrelated index changes and account for binary files.
3. Review · Bound and partition model inputs · `internal/review/budget.go`, `internal/review/prompt.go`, `internal/review/review_test.go` · Depends on scrute-01, scrute-02 · Apply exclusions before submission. Respect the diff budget and report omitted files.
4. Review · Validate findings against each submitted chunk · `internal/review/runner.go`, `internal/review/review.go`, `internal/review/review_test.go` · Depends on scrute-03 · Require an issues array and line fields, reject unknown file and line references, retry once and withhold invalid model output.
5. CLI · Verify provider selection, output and failure exits · `internal/provider/openai/openai_test.go`, `internal/provider/anthropic/anthropic_test.go`, `internal/render/render_test.go`, `internal/cli/cli_test.go` · Depends on scrute-04 · Check severity thresholds, summaries and provider errors against local stubs for both adapters.
6. Git · Review a real push range through the opt-in hook · `internal/hook/hook.go`, `internal/hook/hook_test.go`, `internal/cli/cli_test.go` · Depends on scrute-02, scrute-05 · Run the hook against branch updates in a temporary Git repository. Preserve unrelated hooks during uninstall.
7. Packaging · Build distributions and correct provider disclosures · `go.mod`, `.goreleaser.yaml`, `site/index.html`, `README.md` · Depends on scrute-05, scrute-06 · Build all six binaries and state which content reaches providers. Use a valid Go panic example.
8. Hosting · Restore the public site · `README.md` · Depends on scrute-01, scrute-02, scrute-03, scrute-04, scrute-05, scrute-06, scrute-07 · Restore the static guide and verify release links. Confirm both providers against a throwaway repository with synthetic changes and authorized accounts before promising live review quality.

## Parallel work

Work on the Git reader and configuration independently. Adapter fixtures and rendering can be tested separately against the response schema.

## Assumptions and risks

- The tool sends selected diff and context to the chosen provider. Local HTTP fixtures verify the integration contract. Model account access, cost and finding quality require separate evaluation.
- Local tests use synthetic data. No public deployment, registry publication or live provider write was attempted.
- The README and product success criteria define scope. Core, Workflow and Release are dependency groups for this audit. They are not named milestones from the original vision.
