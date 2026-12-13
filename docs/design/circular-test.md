# Circular test candidates in auto debt

Issue #483 describes a test whose inputs or expected answers change together
with a product mapping. For example, deleting a code from a product list
also deletes a case in a test that loops over that list. A reviewer can check
the candidate by changing the product mapping once and running the test.

## What is reported

The scanner follows local bindings up to four levels. It looks for a test
assertion that uses a product function and a collection or table function
referenced directly by that function. Registry counts and scalar constants
are excluded to reduce noise. A candidate suggests a shared source. It does
not prove that the whole test lacks independent coverage.

- Go uses the AST of product and test files in one directory. It checks
  testify assertions and conditions leading to test failures.
- TypeScript and JavaScript use named relative imports, it/test callbacks,
  expect and assert. Common fixture and test support module names are
  excluded. Dynamic imports and arbitrary re-exports are outside the scan.
- Rust uses free functions and tables with inline cfg(test) modules or
  linked test modules declared with mod and optional path attributes.
  It resolves links against indexed files only. It also recognizes mappings
  implemented with match. A separate hint covers a fixture helper in a
  linked test module that imports a sibling mapping via
  `use super::super::<module>::<mapping>` and calls it in a let binding.
  The scanner cannot prove that the fixture reaches the judgment. Standalone
  integration crates, macro expansion and arbitrary module chains are outside
  the scan.

## Reporting and declarations

The CLI reports candidates in auto debt and auto debt check. Candidates
do not enter the baseline, cleanup ranking or Stop gate. A circular-test
declaration uses the test name and the location to prefer a matching file.
Moving a test preserves its declaration. Once the candidate disappears the
row is reported for removal without blocking.

A candidate matching a mirror row's pinned-by test names the row. Test names
can collide. Check the actual test before changing it. Missing mirror tests
retain the existing bad-declaration failure. The initial generated AC-10
incorrectly assumed that this failure should be removed.

## Validation

On 2026-12-13 the branch CLI reported 23 candidates on ADK 2f5feb67 and
60 on desktop c627736ae, including first_use_tests.rs line 30. These are
candidate counts. Precision has not been established. In particular, a
test may deliberately check consistency with a registry or contain separate
literal assertions. This uncertainty is why the rule only reports.
