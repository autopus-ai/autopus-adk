# Compare alternatives before adopting a change

Use a comparison for a measured bottleneck, a recurring defect or an explicit optimization request. Keep ordinary fixes small. Write down the target, the behavior that must stay intact, and a reason the proposed optimization might make things worse.

## Reproduce and measure

Build exploratory commits from one baseline. For the final implementation, start again at the baseline and carry over the smallest useful idea. Never merge the experimental branch into the final one. Review and verify the final diff as usual.

```sh
auto experiment compare --base main --trial trial-a --trial trial-b \
  --final clean-rewrite --driver /absolute/path/to/trusted-driver \
  --cases docs/examples/compare-cases.json \
  --metric payload --unit bytes --direction minimize --target 300000 --runs 3
```

The named Git revisions must exist locally. Each run checks out a fresh temporary copy of the tracked files. The external executable receives one JSON string per line on stdin in [case order](examples/compare-cases.json). It must emit one JSON object per line. For example, a correct implementation might produce these four decisions.

```jsonl
{"actual":"deny"}
{"actual":"deny"}
{"actual":"allow"}
{"actual":"ok","metric":253000,"unit":"bytes"}
```

Use only trusted drivers and revisions. The driver runs with your permissions and environment. Temporary checkouts separate working files but do not restrict network or file access. Pin dependencies and use the same fixture, toolchain and machine conditions. The report hashes the driver and cases, records commit IDs and diff sizes, and does not store raw inputs or output. It cannot verify that the driver honestly measures the chosen property.

- For pure performance comparisons use benchmark and control cases only. Every comparison needs at least one benchmark. Each run sums nonnegative benchmark measurements in one unit, then the report takes the median across runs. Elapsed time includes checking out the snapshot. Delta is the observed value minus the baseline. A zero baseline has no percentage change.
- For a defect, supply one original case and at least one distinct related input that exercises the same cause. Both must fail on the baseline. Every control and benchmark must pass there. All cases must pass in every final run. Only that combination can show `root_fixed`. The oracle author is responsible for the relationship between cases.
- Omit `--final` to explore. A trial can meet a target without making the overall result `achieved`. A final revision containing a trial commit is refused. Git history alone cannot establish how code was written. Check the final diff for copied workarounds.
- A target miss is reported as `achieved: false`. A bad baseline or invalid final result exits nonzero. There is no automated promotion, reset, test deletion or change to the active evaluation set.

## From a real failure to an evaluation

Once a fix is verified, record sanitized expected and observed behavior against its actual commit. In this example the failing operation allowed a forbidden action.

```sh
auto checklist record --source review --cause validation:account \
  --pattern 'Invalid account accepted' --resolution 'Use common validator' \
  --missed-by 'Only valid accounts were exercised' --when-path 'pkg/account/**' \
  --expected deny --actual allow --repro 'checkout fixture'
```

After the exact head has passed independent review and PR checks, the existing feedback worker sends eligible lessons from that PR to quarantined intake. A CI lesson also needs the corresponding recovered failure on the same PR. Missing evidence is deferred. Use `auto harness feedback --json` to see `run.eval`. Use `--refresh` to recheck a completed receipt after adding evidence. The repro text is never executed.

Pass an open ID with `--candidate GTC-…` to the comparison above. The original expected result and observed baseline failure must match that record. Manual review and the existing `auto eval harness promote` process remain separate. Never infer the expected behavior from a successful CI rerun.

## Measure coverage and resources

```sh
auto verify mutate --test-value --json
auto harness report --rule-evidence docs/examples/rule-evidence.json --without validation,schema --json
auto telemetry models --input docs/examples/model-comparison.json --json
```

The first command runs changed Go tests against the unmutated source and against overlays. It reports detected, missed, unique and unjudged mutations by test. The numbers reference the outcome list starting at 1. Overlap is reported only for complete, identical nonempty detection sets. A failing baseline stops mutation. Equivalent detections do not justify deleting a test.

The second command simulates removing rules together on the same labelled inputs. The [example](examples/rule-evidence.json) loses a shared detection if both rules disappear. A clean case detected by a rule is a false positive. An explicit empty detector list means no detection. Omitted lists are invalid. Review the reason for any unique detection before changing a rule.

The third command compares **recorded** model runs. The [example](examples/model-comparison.json) contains synthetic observations. Supply the full task, model and alternative matrix, ordered retries, actual usage and costs and a common 0–100 score. Mismatched conditions and incomplete or failed observations are excluded from efficiency comparisons. A zero denominator yields no ratio. The command makes no provider calls or model changes.
