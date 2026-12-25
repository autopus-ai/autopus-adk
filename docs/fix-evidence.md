# Checking a fix across entry points

Run `auto impact --find <symbol>` before editing. Trace the failing input to
the owner and check each caller. Add one Git trailer per path to a `fix:`,
`fix(scope):` or `review-fix:` commit. For example,

```text
Fix-Path: Enqueue fixed
Fix-Path: Wake verified
Fix-Path: Preview excluded read-only preview has no run
```

`auto debt check --base origin/main` warns about missing or malformed path
evidence on non-merge fix commits. Without a resolved base it checks HEAD.
The list is a reviewer aid and cannot prove that every caller was found.
See [Go context warnings and owner declarations](design/debt.md) for
project-specific enforcement.

## Exercising the production entry point

Run the regression alone. Use the location of the production function
from the first column of Go's report, without its trailing colon.

```sh
go test ./queue -run '^TestRetry$' -count=1 -coverprofile=retry.out
go tool cover -func=retry.out
auto debt check --coverprofile retry.out --entrypoint example.org/app/queue/run.go:42
```

Repeat `--entrypoint` for each expected function. A missing location is
an input error. Zero coverage gives an advisory. Coverage can come from
setup code, so inspect the assertion too. Regenerate the profile on the
current source after every edit.

For a temporary reviewer test that asserts the **broken** behavior, save
`go test -json ./queue -run '^TestBugPresent$' -count=1` output before
and after the fix. Keep the test identical. The second command should
exit nonzero. Check both logs with
`auto debt check --repro-before before.json --repro-after after.json`.
This requires a pass followed by a failure for the same single top-level
test. Inspect the failure to confirm its cause. Keep a permanent regression
test that asserts the corrected behavior.

## Recurring review findings

```sh
auto review record --verdict changes --structure fail --class symptom-fix --cause turn-identity --evidence 'Wake loses the run in TestRetry'
auto review check --base origin/main
```

Local reviews on two distinct commits with the same cause on the first-parent
path from HEAD back to the base trigger a merge check failure. After an
independent review and successful verification of the corrected tree,
record the resolution explicitly and rerun the check.

```sh
auto review record --verdict pass --resolves-cause turn-identity --evidence 'TestRetry and TestWake passed through the shared owner'
auto review check --base origin/main
```

Before merging a branch into an integration branch, check that branch
against it. Once merged, `auto review check` on the integration branch
fails with `unreviewed_merge` for a branch that has no passing review.

```sh
auto review check --head feature/x --base integration/next
```

## Tests that prove something

A test the change adds or edits proves nothing when it is skipped. The
Stop hook sends the session back once for it. In CI, pass the run's log.

```sh
go test -json ./... > test.json
auto debt check --base origin/main --test-log test.json
```

A test that cannot run in this environment says why inside it or right
above it, `// autopus:allow skipped-test <reason>`.

A test that turns red on broken code may have failed in its setup. Break
the rule in a copy of the file and name the message you expect.

```sh
auto verify red --package ./queue --test TestKeepsContact \
  --overlay queue/dedupe.go=/tmp/broken.go --expect 'lost the contact'
```

It exits 0 when the test fails with that message, 3 when it still passes,
4 when it fails for another reason, 5 when the broken copy does not
compile and 6 when the unbroken run is no reference.
