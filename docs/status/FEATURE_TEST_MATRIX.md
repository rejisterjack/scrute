# Scrute feature verification

Local run on macOS arm64, 30 December 2026. Tested commit `241dd55b6b4bb5405ce93187ec03afb6fa942c08`.

The matrix covers 8 historical features and 8 implementation tasks. 6 rows have local evidence, 0 need additional review and 2 need external verification.

Use the row IDs with [the JSON index](feature-test-matrix.json). Source pointers are zero-based JSON indices in [the audit](project-status.json). Each row links to a relevant suite, implementation check or manual inspection target. A shared suite can cover several rows. Passing it does not establish all feature acceptance criteria.

## Feature index

| ID | Feature | Task IDs | Implementation sample | Test or inspection | Review |
| --- | --- | --- | --- | --- | --- |
| scrute-001 | Validate configuration and recursive exclusions | scrute-01 | [`internal/config/config.go`](../../internal/config/config.go) | [`internal/config/config_test.go`](../../internal/config/config_test.go) | local evidence |
| scrute-002 | Select staged changes and commit ranges | scrute-02 | [`internal/gitdiff/gitdiff.go`](../../internal/gitdiff/gitdiff.go) | [`internal/gitdiff/gitdiff_test.go`](../../internal/gitdiff/gitdiff_test.go) | local evidence |
| scrute-003 | Bound and partition model inputs | scrute-03 | [`internal/review/budget.go`](../../internal/review/budget.go), [`internal/review/prompt.go`](../../internal/review/prompt.go) | [`internal/review/review_test.go`](../../internal/review/review_test.go), [`internal/config/config_test.go`](../../internal/config/config_test.go) | local evidence |
| scrute-004 | Validate findings against each submitted chunk | scrute-04 | [`internal/review/runner.go`](../../internal/review/runner.go), [`internal/review/review.go`](../../internal/review/review.go) | [`internal/review/cancel_test.go`](../../internal/review/cancel_test.go), [`internal/review/review_test.go`](../../internal/review/review_test.go), [`internal/render/render_test.go`](../../internal/render/render_test.go) | local evidence |
| scrute-005 | Verify provider selection, output and failure exits | scrute-05 | [`internal/provider/provider.go`](../../internal/provider/provider.go), [`internal/provider/openai/openai.go`](../../internal/provider/openai/openai.go) | [`internal/provider/provider_test.go`](../../internal/provider/provider_test.go), [`internal/provider/anthropic/anthropic_test.go`](../../internal/provider/anthropic/anthropic_test.go), [`internal/provider/openai/openai_test.go`](../../internal/provider/openai/openai_test.go) | external required |
| scrute-006 | Review a real push range through the opt-in hook | scrute-06 | [`internal/hook/hook.go`](../../internal/hook/hook.go) | [`internal/hook/hook_test.go`](../../internal/hook/hook_test.go), [`internal/cli/cli_test.go`](../../internal/cli/cli_test.go) | local evidence |
| scrute-007 | Build distributions and correct provider disclosures | scrute-07 | [`go.mod`](../../go.mod), [`.goreleaser.yaml`](../../.goreleaser.yaml) | [`scripts/verify-release.sh`](../../scripts/verify-release.sh) | local evidence |
| scrute-008 | Restore the public site | scrute-08 | [`README.md`](../../README.md) | [`scripts/check-guide.cjs`](../../scripts/check-guide.cjs), [`scripts/verify-release.sh`](../../scripts/verify-release.sh) | external required |

## Task cross-reference

Use [the plan](IMPLEMENTATION_PLAN.md) for ordering and acceptance criteria. Inferred work is mapped to its affected features. For results, read [the verification notes](RELEASE_VERIFICATION.md) and [Production readiness](PRODUCTION_READINESS.md).

| Task | Deliverable | Related features |
| --- | --- | --- |
| scrute-01 | Validate configuration and recursive exclusions | scrute-001 |
| scrute-02 | Select staged changes and commit ranges | scrute-002 |
| scrute-03 | Bound and partition model inputs | scrute-003 |
| scrute-04 | Validate findings against each submitted chunk | scrute-004 |
| scrute-05 | Verify provider selection, output and failure exits | scrute-005 |
| scrute-06 | Review a real push range through the opt-in hook | scrute-006 |
| scrute-07 | Build distributions and correct provider disclosures | scrute-007 |
| scrute-08 | Restore the public site | scrute-008 |
