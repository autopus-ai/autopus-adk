<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Impact names the browser specs reached by a changed screen
Given a project with a Playwright spec that visits a screen, and a change that edits that screen
When the user runs `auto impact`
Then the output names that spec's file path as a step to run

### AC-2: Impact names the browser specs reached by a changed API path
Given a Playwright spec that depends on an API path, and a change that edits the handling of that API path
When the user runs `auto impact`
Then the output names that spec's file path as a step to run

### AC-3: Impact names the browser specs reached by a changed fixture
Given a Playwright spec that uses a fixture, and a change that edits that fixture
When the user runs `auto impact`
Then the output names that spec's file path as a step to run

### AC-4: Impact names the browser specs reached by a changed shared component
Given a component used by several screens that Playwright specs visit, and a change that edits only that component
When the user runs `auto impact`
Then the output names the specs of the screens that use the component as steps to run

### AC-5: Changes that reach no browser spec add no browser step
Given a project with Playwright specs and a change that reaches none of them
When the user runs `auto impact`
Then the output lists no Playwright spec as a step to run

### AC-6: The harness never runs the browser specs itself
Given a change that reaches a Playwright spec which would write a marker file when run
When the user runs `auto impact` and then ends the session so the Stop hook runs
Then the spec is shown as a step to run and the marker file does not exist

### AC-7: Direct impact is shown apart from the full affected list
Given a change that reaches one spec directly and other specs only through a shared component
When the user runs `auto impact`
Then the output shows the directly affected spec under its own heading, separate from the full affected list

### AC-8: The full affected list stays short in text output
Given a change that affects a very large number of Playwright specs
When the user runs `auto impact` with text output
Then the full affected list shows only some of the specs together with the count of those not shown, and the direct impact remains visible

### AC-9: A mock lacking a new Go response field is listed
Given an existing Go struct with json tags used as an API response, a mock or fixture that answers with that response, and a change that adds a field to the struct but not to the mock
When the user runs `auto impact`
Then the output lists the mock or fixture file and the name of the missing field

### AC-10: A mock lacking a new TypeScript response field is listed
Given an existing TypeScript API response type, a mock or fixture that answers with that type, and a change that adds a field to the type but not to the mock
When the user runs `auto impact`
Then the output lists the mock or fixture file and the name of the missing field

### AC-11: A mock that already has the new field is not listed
Given a change that adds a field to an existing API response type and adds the same field to every mock and fixture that answers with it
When the user runs `auto impact`
Then the output lists no mock or fixture as missing that field

### AC-12: The Stop hook warns about a stale mock but never blocks
Given a change that adds a field to an existing API response type, a mock that still answers without it, and no other problem in the change
When the session stops, and stops again without the mock being fixed
Then the Stop hook output warns with the mock and the missing field, and neither stop is blocked

### AC-13: A skipped test that the change added or edited sends the session back once
Given a change that adds or edits a Go test, and that test is skipped in the Stop hook's own run
When the session stops
Then the stop is blocked and the message names the test as "not proven"

### AC-14: The same skipped test does not send the session back a second time
Given a session that was already sent back once for a skipped test, with that test still skipped and no other problem
When the session stops again
Then the stop is not blocked for that test

### AC-15: A test whose every subtest was skipped is not proven
Given a change that adds or edits a Go test, and every one of its subtests is skipped in the Stop hook's own run
When the session stops
Then the stop is blocked once and the message names the test as "not proven"

### AC-16: A test with at least one subtest that ran is not reported
Given a change that adds or edits a Go test, and in the Stop hook's own run one subtest passes and another is skipped
When the session stops
Then the stop is not blocked for that test and the test is not reported as "not proven"

### AC-17: A skipped test the change did not touch is not reported
Given a Go test that the change neither added nor edited and that is skipped in the Stop hook's own run
When the session stops
Then the stop is not blocked for that test

### AC-18: A skipped test is allowed with a reason
Given a changed Go test marked `autopus:allow skipped-test needs a live database` that is skipped in the Stop hook's own run
When the session stops
Then the stop is not blocked for that test

### AC-19: A skipped-test allowance without a reason does not count
Given a changed Go test marked `autopus:allow skipped-test` with no reason that is skipped in the Stop hook's own run
When the session stops
Then the stop is blocked once and the message names the test as "not proven"

### AC-20: CI fails on a changed test that the test log shows as skipped
Given a change that adds or edits a Go test, and a `go test -json` output file in which that test, or every one of its subtests, was skipped
When the user runs `auto debt check --test-log <file>`
Then the command exits non-zero and the output names the test as "not proven"

### AC-21: CI passes when the changed tests ran or are allowed with a reason
Given a `go test -json` output file in which every changed Go test either ran and passed or was skipped and carries `autopus:allow skipped-test <reason>`, and no other debt
When the user runs `auto debt check --test-log <file>`
Then the command exits 0

### AC-22: An unusable test log is not treated as proof
Given a path that does not exist or a file that is not `go test -json` output
When the user runs `auto debt check --test-log <file>`
Then the command exits non-zero and the output says the test log could not be used

### AC-23: A test that always skips itself fails without a log
Given a change that adds or edits a Go test that skips itself unconditionally, with no allowance
When the user runs `auto debt check` without `--test-log`
Then the command exits non-zero and the output names the test

### AC-24: A conditional skip does not fail without a log
Given a change that adds a Go test that skips itself only under a condition, and no other debt
When the user runs `auto debt check` without `--test-log`
Then the command exits 0

### AC-25: A partial copy written by the change fails the debt check
Given a change that writes a Go literal which copies two fields from a value of its own type and leaves another field out
When the user runs `auto debt check`
Then the command exits non-zero and the output names the file, the line and the field left out

### AC-26: An existing partial copy fails when the change adds the field it lacks
Given an existing Go literal that copies every field from a value of its own type, and a change that adds a field to the type without touching the literal
When the user runs `auto debt check`
Then the command exits non-zero and the output names the literal's file and line and the new field

### AC-27: A partial copy blocks a stop once
Given a change that causes a partial copy, either by writing the literal or by adding the field it lacks
When the session stops, and then stops again with the literal unchanged and no other problem
Then the first stop is blocked with a message naming the literal and the second stop is not blocked for it

### AC-28: Literals outside the partial-copy rule are not reported
Given a change that writes one Go literal copying only one field from a value of its own type, one copying every field, and one copying fields from a value of a different type, and no other debt
When the user runs `auto debt check`
Then the command exits 0 and none of the three literals is reported

### AC-29: An old partial copy the change did not cause is not reported
Given a partial copy that existed before the change, where the change neither wrote it nor added a field it lacks, and no other debt
When the user runs `auto debt check`
Then the command exits 0 and the literal is not reported

### AC-30: A partial copy is allowed with a reason
Given a partial copy written by the change and marked `autopus:allow partial-copy public view omits the secret`, and no other debt
When the user runs `auto debt check` and then the session stops
Then the command exits 0 and the stop is not blocked for that literal

### AC-31: A partial-copy allowance without a reason does not count
Given a partial copy written by the change and marked `autopus:allow partial-copy` with no reason
When the user runs `auto debt check`
Then the command exits non-zero and the output names the literal

### AC-32: Verify red confirms a test that fails with the expected phrase
Given a test that passes on the current file, a deliberately broken copy of that file, and a phrase that the test prints when it fails on the broken copy
When the user runs `auto verify red` with the test, the broken copy and the phrase
Then the command exits 0 and the output says the test failed with the expected phrase

### AC-33: Verify red reports a different failure
Given a broken copy on which the test fails without printing the expected phrase
When the user runs `auto verify red`
Then the command exits with a non-zero status used only for another failure, and the output says the expected phrase was not found

### AC-34: Verify red reports a build failure
Given a broken copy that does not compile
When the user runs `auto verify red`
Then the command exits with a non-zero status used only for a build failure, even if the build output contains the expected phrase

### AC-35: Verify red reports a test that still passes
Given a broken copy on which the test still passes
When the user runs `auto verify red`
Then the command exits with a non-zero status used only for a test that still passes, and the output says so

### AC-36: Verify red reports an unusable reference run
Given a test that does not pass on the unbroken file, or that does not run there at all
When the user runs `auto verify red`
Then the command exits with a non-zero status used only for an unusable reference run, and the output says so

### AC-37: Verify red never writes the work tree
Given a work tree with uncommitted changes and a recorded listing of its files and contents
When the user runs `auto verify red` for each of the outcomes in AC-32 to AC-36
Then the files and contents of the work tree are identical to the recorded listing after every run

### AC-38: Using a reserved state constant outside its owner fails
Given a role in `.autopus/concepts.yaml` that reserves a state constant for its owner, and a change that sets or compares that constant outside the owner
When the user runs `auto debt check`
Then the command exits non-zero and the output names the file, the line, the constant and the owning role

### AC-39: Using a reserved table column outside its owner fails
Given a role in `.autopus/concepts.yaml` that reserves a table column for its owner, and a change that updates that column in SQL outside the owner (reading or filtering by it is allowed)
When the user runs `auto debt check`
Then the command exits non-zero and the output names the file, the line, the column and the owning role

### AC-40: The owner may use what it reserves
Given a role that reserves a state constant and a table column, and a change that sets, compares and updates them only inside the owner, and no other debt
When the user runs `auto debt check`
Then the command exits 0

### AC-41: Existing uses outside the owner fail until they move or the role is a draft
Given a use of a reserved constant outside its owner that existed before the change, and a change that does not touch it and has no other debt
When the user runs `auto debt check`
Then the command exits non-zero and names the older use (a role marked `draft: true` reports nothing)

### AC-42: Sites lists every place outside the owner
Given reserved constants and columns that are set, compared or updated in several places outside their owner, some of them older than the current change
When the user runs `auto debt concepts --sites`
Then the output lists the file and line of every such place, including the older ones

### AC-43: Sites works on a merged tree
Given a tree in which the branches are already merged, with no pending change, and a use of a reserved constant outside its owner that came in through one of those branches
When the user runs `auto debt concepts --sites`
Then the output lists the file and line of that use

### AC-44: Review check fails on an unreviewed merged branch
Given a head with a last reviewed commit, and a branch with product code merged into it after that commit without a passing review of its own
When the user runs `auto review check`
Then the command exits non-zero and the output names the merged branch or its merge commit

### AC-45: A failing review of the merged branch does not count
Given a branch with product code merged into the head after its last reviewed commit, whose own review did not pass
When the user runs `auto review check`
Then the command exits non-zero and the output names the merged branch or its merge commit

### AC-46: A merged branch with its own passing review is accepted
Given a branch with product code merged into the head after its last reviewed commit, with a passing review of its own, and nothing else that fails the check
When the user runs `auto review check`
Then the command exits 0

### AC-47: Merges of the base are ignored
Given a head into which only the base was merged after its last reviewed commit, and nothing else that fails the check
When the user runs `auto review check`
Then the command exits 0 and the merge of the base is not reported as unreviewed

### AC-48: Merges of branches without product code are ignored
Given a head into which a branch without product code was merged after its last reviewed commit, with no review of that branch, and nothing else that fails the check
When the user runs `auto review check`
Then the command exits 0 and that branch is not reported as unreviewed
