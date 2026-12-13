<!-- intent_source: request. Initially written by `auto qa intent`. Review corrected Q1 (Rust unit tests may live in linked files)
     and Q3/AC-10 (issue #483 added advisory checks for existing tests. The previous missing-test gate still applies).
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Rust inline test that loops over a product constant is reported
Given a Rust crate whose product code defines a constant `PRODUCT_CONST` and a function `f` that reads `PRODUCT_CONST`, and an inline `#[cfg(test)]` module containing a test that runs `for x in PRODUCT_CONST { assert!(f(x)) }`
When the user runs `auto debt`
Then the output lists a "circular-test" candidate that names that test and its file

### AC-2: Rust test whose fixture is built from the same function the judged code calls is reported
Given a Rust product function that calls `evidence_contract()`, and an inline `#[cfg(test)]` test that builds its fixture or expected value with `evidence_contract()` and asserts on the result of that product function
When the user runs `auto debt`
Then the output lists a "circular-test" candidate that names that test and its file

### AC-3: Go test with the same circular pattern is reported
Given a Go package whose product code exports a constant or function, and a `_test.go` file whose assertion's expected value is built from that same constant or function, which the code under test also reads
When the user runs `auto debt`
Then the output lists a "circular-test" candidate that names that Go test and its file

### AC-4: TypeScript test with the same circular pattern is reported
Given a TypeScript module whose product code exports a constant or function, and a TypeScript test file whose assertion's expected value is built from that same constant or function, which the code under test also reads
When the user runs `auto debt`
Then the output lists a "circular-test" candidate that names that TypeScript test and its file

### AC-5: Tests with independent literal expected values are not reported
Given Go, TypeScript and Rust tests that check the same product code against expected values written as literals in the test itself, with no use of the product constant or function in the expected value
When the user runs `auto debt`
Then the output lists no "circular-test" candidate for any of those tests

### AC-6: Circular-test candidates do not fail `auto debt check`
Given a project where the only new finding is one or more "circular-test" candidates
When the user runs `auto debt check`
Then the candidates show up in the output and the command exits with the same code it gives for the same project without those candidates

### AC-7: Circular-test candidates do not block the Stop hook
Given a project where the only new finding is one or more "circular-test" candidates
When the Stop hook runs
Then the hook does not block the session because of those candidates

### AC-8: pinned-by entry pointing at a test with its own independent literal is accepted
Given a false-positives.tsv entry whose reason is `pinned-by: <test>`, and that test asserts against an independent literal
When the user runs `auto debt`
Then the output reports no problem for that false-positives.tsv entry

### AC-9: pinned-by entry pointing at a circular test is flagged
Given a false-positives.tsv entry whose reason is `pinned-by: <test>`, and that test's expected value comes from the same constant or function that the product code reads
When the user runs `auto debt`
Then the output flags that false-positives.tsv entry as pinned by a test that lacks an independent literal, and `auto debt check` exits with the same code it gives without this flag

### AC-10: pinned-by entry pointing at a test that does not exist is flagged
Given a false-positives.tsv entry whose reason is `pinned-by: <test>`, and no test with that name exists
When the user runs `auto debt`
Then the output identifies the missing mirror test and its false-positives.tsv row as a bad declaration, and `auto debt check` exits 1 instead of 0
