# Scrute performance report

Local run on macOS arm64, 30 December 2026. Tested commit `241dd55b6b4bb5405ce93187ec03afb6fa942c08`.

Parse and validate a review referring to a Unicode filename and a known line.

| Operation | Samples in ns per operation | Median in ns |
| --- | --- | --- |
| `BenchmarkValidateReview` | 2368.0, 2310.0, 2290.0 | 2310.0 |

## Repeat and extend

Run `scripts/verify-release.sh performance` from a clean checkout. Archive the machine details and raw output. Repeat three times on an otherwise idle host using the same inputs and a known good revision. These local measurements include shared-machine effects. They do not establish production capacity.

## Sustained workload still required

Repeatedly review small and large staged diffs with Unicode paths, ignored files and invalid provider output. Cancel during retries. Record process memory, latency and provider calls. Worktree and index checksums must remain unchanged.

Use disposable data. Record a cold baseline, warm up for five minutes and run for 60 minutes at the expected peak rate. Then ramp to twice that rate in a controlled environment and drain. Capture throughput, error counts, p50, p95 and p99 latency, CPU, memory and queue depth where applicable every minute. Compare steady state and recovery with the baseline. Stop on an integrity failure, growing backlog that fails to drain or a breached service objective. Record the workload, threshold, decision and raw trace for each supported platform.

[Release checklist](RELEASE_CHECKLIST.md) · [Production readiness](PRODUCTION_READINESS.md)
