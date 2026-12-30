# Scrute implementation progress

2026-12-30 · dev · baseline `5ddd82a`

7 local acceptance groups passed. One public check failed. Counts cover the groups below and do not measure feature completeness by percentage.

- scrute-01 · ✅ Done · Reject unknown settings and invalid globs. Match recursive patterns at zero and multiple directory levels.
- scrute-02 · ✅ Done · Distinguish committed ranges from unrelated index changes and account for binary files.
- scrute-03 · ✅ Done · Apply exclusions before submission. Respect the diff budget and report omitted files.
- scrute-04 · ✅ Done · Require an issues array and line fields, reject unknown file and line references, retry once and withhold invalid model output.
- scrute-05 · ✅ Done · Check severity thresholds, summaries and provider errors against local stubs for both adapters.
- scrute-06 · ✅ Done · Run the hook against branch updates in a temporary Git repository. Preserve unrelated hooks during uninstall.
- scrute-07 · ✅ Done · Build all six binaries and state which content reaches providers. Use a valid Go panic example.
- scrute-08 · 🛑 Broken · Restore the static guide and verify release links. Confirm both providers against a throwaway repository with synthetic changes and authorized accounts before promising live review quality.

The public URL returned DEPLOYMENT_DISABLED. Restore hosting and deploy the reviewed revision, then repeat the public check. See [verification](RELEASE_VERIFICATION.md).

## Latest release evidence

[Production readiness](PRODUCTION_READINESS.md) · [Feature matrix](FEATURE_TEST_MATRIX.md) · [Release checklist](RELEASE_CHECKLIST.md)
