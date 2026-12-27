# Measuring the two longest baseline-cache waits in verifygate

Date: 2026-12-27. The objective was to keep both tests under 35 seconds combined while preserving the real Git snapshot, Go test process, deadline cutoff, and cache verdicts. This optimization changes only test fixtures. Production deadlines, early-cut logic and cache policy stay the same.

## Method

One local macOS arm64 observation per revision in fresh Git snapshots with Go 1.27.5, `-race`, and coverage. Both the trial and the final revision were built independently from `1baa4ddf`. The trial changed the HEAD sleep from 40s to 18s, its budget from 80s to 34s, and the shell delay from 24s to 6s in a 7.5s window. It relies on a fast compiler to leave the 30s minimum HEAD budget, so the release uses a signal instead.

`auto experiment compare` measured the sum of the two top-level elapsed times in the JSON test events. A missing, skipped or failing test was ineligible. The package column covers only the two selected tests. The last column includes snapshot preparation and Go compilation but excludes the lease queue. These figures are a local experiment, not a forecast for hosted runners or a claim about the entire CI pipeline.

| Revision | HEAD recall | Known failure | Selected package run | Driver wall |
|---|---:|---:|---:|---:|
| Baseline | 160.98s (pass) | 24.31s (pass) | 186.38s (pass) | 203.43s |
| Scaled windows | 69.23s (pass) | 6.32s (pass) | 76.64s (pass) | 82.60s |
| Retry signal | 6.26s (pass) | 7.86s (pass) | 15.22s (pass) | 20.98s |

Combined test elapsed went from 185.29s to 14.12s (92.4% reduction). The final run includes a third HEAD case to prove the fallback still works for a matching partial result.

## Why the checks still exercise the failure

- `TestRunCharged_ThisHEADRunOverridesRecall` still runs a real `go test -json -count 2` with the original fixture’s 80s safety budget. Only the second invocation of the HEAD function creates the retry marker and waits. The test context then expires after a short drain interval. The first invocation has already returned a pass, a different failure, or the same failure. The stop must block in the first two cases and recall in the third. The marker check rules out a timeout while compiling.
- `TestRunCharged_PassesKnownFailuresToTheStep` still exercises a live subprocess beyond the early cutoff. Its delay is 7.5s inside a 9s window, between the 6s cut and the deadline. The shorter window gives less scheduling slack. Startup does not compile Go in the measured step.
- Two separate `auto verify red` overlays removed the fresh HEAD disagreement check and ignored the known-failure keys. Both caused the intended assertions to fail. Restoring the implementation passed again.

To repeat the measurement at a checked-out revision, run the same command in each checkout and compare the top-level `pass` events and package elapsed. Inspect skipped or failed events before accepting timings.

```sh
auto disk lease --cpu 2 --mem 4G -- go test -json -race -count=1 -coverprofile=coverage.out ./pkg/verifygate \
  -run '^(TestRunCharged_ThisHEADRunOverridesRecall|TestRunCharged_PassesKnownFailuresToTheStep)$'
```
