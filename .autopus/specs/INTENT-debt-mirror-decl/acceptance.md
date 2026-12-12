<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: A mirror row with a reason suppresses the matching mirror finding
Given a project where `auto debt` reports a mirror finding
And `.autopus/debt/false-positives.tsv` has a `mirror` row whose key matches that finding and whose reason is not empty
When the user runs `auto debt`
Then the output no longer lists that mirror finding
And the output shows no error or warning about the `mirror` row

### AC-2: A mirror row with no reason is rejected like other kinds
Given `.autopus/debt/false-positives.tsv` has a `mirror` row with an empty reason
When the user runs `auto debt`
Then the result matches what happens when a row of another kind has an empty reason: the same exit code and the same kind of message, naming the `mirror` row
And that row does not suppress the mirror finding it names

### AC-3: A mirror row with no matching finding is reported as stale
Given `.autopus/debt/false-positives.tsv` has a `mirror` row with a reason
And no current mirror finding matches that row
When the user runs `auto debt`
Then the output reports that `mirror` row as stale, the same way stale rows of other kinds are reported

### AC-4: A mirror row still matches after the code moves to another line
Given a `mirror` row with a reason suppresses a mirror finding
And the code behind that finding is moved to a different line number without other changes
When the user runs `auto debt`
Then that mirror finding is still suppressed
And the `mirror` row is not reported as stale

### AC-5: `auto debt --keys` prints mirror rows
Given a project where `auto debt` reports `mirror` items (a Go type and its TypeScript twin) that no row declares yet
When the user runs `auto debt --keys`
Then the output includes a copyable row for each undeclared `mirror` item, its key starting with `mirror\u0000`, with an empty reason column, the way it prints rows for the other declarable kinds
And once those rows are pasted with reasons, `auto debt` reports no `mirror` item

### AC-6: A pinned-by reason names a parity test that exists
Given a `mirror` row whose reason has the form `pinned-by: <test name>`
When the named test appears in a test file of the project and the user runs `auto debt`
Then the row declares the mirror like any other reason
And when no test file mentions that name (the parity test was deleted), the row is reported as a bad declaration naming the test, and the mirror is reported again

### AC-7: A pinned-by reason with no test name is rejected
Given a `mirror` row whose reason is `pinned-by:` with nothing after it
When the user runs `auto debt`
Then the row is rejected in the same way as a row with no reason, and the message names that row
