# Scrute production readiness

**Local suite passed. Public release on hold.** Local run on macOS arm64, 30 December 2026. Tested commit `241dd55b6b4bb5405ce93187ec03afb6fa942c08`.

The homepage returned HTTP 402 with DEPLOYMENT_DISABLED. Verify the project restriction with the hosting provider before promotion.

[Feature matrix](FEATURE_TEST_MATRIX.md) · [Performance](PERFORMANCE_REPORT.md) · [Release checklist](RELEASE_CHECKLIST.md) · [Machine-readable evidence](release-readiness.json)

## Scope

The matrix covers 8 historical features and 8 implementation tasks. 6 rows have local evidence, 0 need additional review and 2 need external verification.

54 Go top-level tests passed under the race detector, with zero test skips. The provider and Git fixtures include cancellation before dispatch and before a retry. Chromium checked heading, anchor targets and horizontal overflow on the local guide at nine widths.

## Reproduce locally

Go 1.27.5, Git, golangci-lint v2, staticcheck, govulncheck, GoReleaser v2 and shasum. Install Git, Bash, Python 3 and actionlint. Ensure the required loopback ports are free and provision disposable services only.

Run `scripts/verify-release.sh all` from the repository root at the intended commit. The runner uses committed sources. Check the printed result location, confirm the commit, require a zero exit and inspect each step for skipped cases. Keep raw logs private and redact credentials before sharing evidence.

Run `python3 scripts/check-release-evidence.py` to check references and summary counts. The workflow runs this consistency check after checkout. It does not retest the product or authorize publication.

Use `quick` for rapid feedback, `full` for integration, `release` for packaging or publication checks, `performance` for measurements and `all` for the combined run. See [`scripts/verify-release.sh`](../../scripts/verify-release.sh) for the exact selection. Keep toolchain caches separate from test data and avoid overlapping runs sharing fixed ports.

## Recorded results

Statements 83.0%. Go race profile across all selected packages using `-coverpkg=./...`. Separate subprocesses and browser runs do not contribute.

Full coverage targets, the 60-minute workload and the complete platform matrix remain unproven. Timings below are individual step durations. Zero seconds can mean a sub-second command.

| Step | Seconds | Exit |
| --- | --- | --- |
| `workflows` | 0 | 0 |
| `modules` | 8 | 0 |
| `tidy` | 0 | 0 |
| `vet` | 4 | 0 |
| `unit` | 13 | 0 |
| `static` | 1 | 0 |
| `race` | 28 | 0 |
| `check-skips` | 0 | 0 |
| `coverage` | 0 | 0 |
| `binary` | 4 | 0 |
| `linter` | 2 | 0 |
| `advisory` | 8 | 0 |
| `config` | 1 | 0 |
| `archives` | 26 | 0 |
| `benchmark` | 3 | 0 |

## Local artifact identity

| Local file | SHA-256 |
| --- | --- |
| `scrute_0.2.1-SNAPSHOT-241dd55_darwin_amd64.tar.gz` | `56ffb41e7c85ce12db64c852257108dbe8bae25731de8f70b63667109a21f53e` |
| `scrute_0.2.1-SNAPSHOT-241dd55_darwin_arm64.tar.gz` | `d0189d6c79577188dd09406f449a40b7dafdeaadf03e0ad35cfb73448bfeac5d` |
| `scrute_0.2.1-SNAPSHOT-241dd55_linux_amd64.tar.gz` | `4282c0e95309f13dbe00bf07b2d4e3e62266f12efc6d7b69a4b47cd2b2294909` |
| `scrute_0.2.1-SNAPSHOT-241dd55_linux_arm64.tar.gz` | `1fd81b6944d946c1ba4c4556754207ceb29512463125afa49b8720f716e161ed` |
| `scrute_0.2.1-SNAPSHOT-241dd55_windows_amd64.zip` | `7f09ff22aa67e64cc11342cc847bee24b28179583a9805371b158db2a4ca6115` |
| `scrute_0.2.1-SNAPSHOT-241dd55_windows_arm64.zip` | `74e27fa58b370b66dffc6090079037209357e3b46378b2632434e842fc26a902` |
| `scrute` | `371204a781bbcda38a0cd65c9f63027536b2d3989753798b8e586c74cdc40971` |

## Guide browser checks

A separate browser run checked the local guide at nine widths from 320 to 1920 px. Chromium and WebKit passed the [guide test](../../scripts/check-guide.cjs). An offline Linux Firefox ESR container separately verified one main heading, local anchors and horizontal overflow at the same widths.

Reproduce on a host that supports all three Playwright engines. Use Node 24 and a temporary dependency directory. To test one installed engine, append its name to the last command.

```bash
tools=$(mktemp -d)
npm install --prefix "$tools" --no-save playwright@1.66.1
"$tools/node_modules/.bin/playwright" install chromium firefox webkit
NODE_PATH="$tools/node_modules" node scripts/check-guide.cjs
```

## External checks

| UTC | Read-only GET | HTTP | Provider response |
| --- | --- | --- | --- |
| 2026-12-30T13:21:59+00:00 | https://scrute.rejisterjack.com/ | 402 | x-vercel-error: DEPLOYMENT_DISABLED |

Check both configured model accounts with approved synthetic diffs. Verify actual finding quality, costs, public documentation and release downloads.

## Recovery

Retain the previous executable and configuration. Inspect hook ownership before replacing it and confirm staged changes and unrelated hooks are preserved.

For earlier results and environment-specific limits see [release verification](RELEASE_VERIFICATION.md). The read-only checks above reflect the last observed public deployment. No publication, migration of live data or release approval follows from a local run.
