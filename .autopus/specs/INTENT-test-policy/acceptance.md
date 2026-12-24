<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Broad local run that CI already covers is refused
Given a project whose GitHub Actions pull request workflow runs `go test ./...`, and no test gate setting has been changed
When an agent runs `go test ./...` through the Claude Code Bash tool
Then the command is refused and no tests run
And the refusal text names the CI workflow or job that covers those tests
And the refusal text gives a narrower test command to run instead

### AC-2: Broad local run that the Stop hook already covers is refused
Given a project whose pull request workflows do not run the test suite, but whose Stop hook runs the whole suite
When an agent runs that same whole suite through the Bash tool
Then the command is refused
And the refusal text names the Stop hook as what covers it and gives a narrower command

### AC-3: Nothing is refused without coverage
Given a project where neither a pull request workflow nor the Stop hook runs the test suite
When an agent runs the whole test suite through the Bash tool
Then the command is allowed and the tests run

### AC-4: Whole suites of every named test tool are recognised
Given projects whose pull request workflow runs the whole cargo, vitest, jest, playwright or pytest suite
When an agent runs the same whole suite locally with that tool
Then each command is refused with the covering job named and a narrower command for that tool

### AC-5: Indirect ways of starting a covered suite are recognised
Given a project whose pull request workflow runs the whole test suite
When an agent starts that suite through a package script, a make target, a lease wrapper, `sh -c`, or a script file
Then each of these commands is refused in the same way as the direct command

### AC-6: Suggested narrower command is accepted
Given an agent's broad test run was refused with a narrower command in the refusal text
When the agent runs that narrower command
Then it is allowed and the tests run

### AC-7: Whole-package run covered by CI is refused
Given a Go package with 20 or more tests, and a pull request workflow that runs all tests of that package
When an agent runs all tests of that package with no filter
Then the command is refused, naming the covering job and a narrower command

### AC-8: Small package boundary is 20 tests
Given one package with 19 tests and one package with exactly 20 tests, both covered by the pull request workflow
When an agent runs each whole package in a separate command
Then the run of the 19-test package is allowed
And the run of the 20-test package is refused

### AC-9: Several small packages in one command
Given two packages with 15 tests each, both covered by the pull request workflow
When an agent runs both whole packages in one command
Then the command is allowed, because each package has fewer than 20 tests

### AC-10: Runs that CI does not repeat are allowed
Given a pull request workflow that runs `go test ./...` with no build tags, race detector, or coverage profile
When an agent runs, in separate commands, `go test ./...` with a build tag CI does not use, with `-race`, with a coverage profile, and with a `-run` filter
Then every one of these commands is allowed and the tests run

### AC-11: Race detector run that CI also performs is refused
Given a pull request workflow that runs `go test -race ./...`
When an agent runs `go test -race ./...`
Then the command is refused and the covering job is named

### AC-12: Repeat count boundary is above 1
Given a pull request workflow that runs `go test ./...`
When an agent runs `go test -count=1 ./...` and, separately, `go test -count=2 ./...`
Then the `-count=1` command is refused
And the `-count=2` command is allowed

### AC-13: Partly covered run is allowed
Given a pull request workflow that runs the tests of only some of the project's packages
When an agent runs one command that includes both covered and uncovered packages
Then the command is allowed and the tests run

### AC-14: Only pull request workflows count as CI coverage
Given a project whose only workflow running the test suite is not triggered by pull requests, and whose Stop hook does not run it
When an agent runs the whole test suite
Then the command is allowed

### AC-15: Coverage follows the workflow files at the time of the command
Given an agent's whole-suite run was refused because a pull request workflow runs the same tests
When the test step is removed from the workflow file and the agent runs the same command again, with no other setup
Then the command is allowed

### AC-16: No per-project configuration is needed
Given a project using the harness in which the user has configured nothing about tests or coverage
When an agent starts a whole-suite run that the project's own pull request workflow already performs
Then the command is refused based on that project's own workflow files

### AC-17: Giving a reason lets the run through
Given a whole-suite command that is refused as a duplicate
When the agent runs `AUTOPUS_TEST_REASON='checking a flaky failure' <command>` with the same command
Then the command is allowed and the tests run

### AC-18: An empty reason is not a reason
Given a whole-suite command that is refused as a duplicate
When the agent runs `AUTOPUS_TEST_REASON='' <command>` with the same command
Then the command is still refused

### AC-19: Hand-written Go mutation loop is refused
Given a project using the harness with the gate on
When an agent runs a hand-written loop that changes Go code and runs tests for each change
Then the command is refused
And the refusal text points to `auto verify mutate` as the command to use instead

### AC-20: Mutation loop refusal does not depend on CI coverage
Given a Go project where neither a pull request workflow nor the Stop hook runs any tests
When an agent runs a hand-written loop that mutates Go code and runs tests
Then the command is refused in favour of `auto verify mutate`

### AC-21: Project setting turns the gate off
Given a project with `hooks.test_gate: false` in its harness configuration
When an agent runs a whole suite that CI covers, or a hand-written Go mutation loop
Then both commands are allowed

### AC-22: Environment variable turns the gate off
Given a session started with `AUTOPUS_TEST_GATE=off` in its environment
When an agent runs a whole suite that CI covers, or a hand-written Go mutation loop
Then both commands are allowed

### AC-23: Anything unreadable or undecidable is allowed
Given a project whose workflow file is malformed or unreadable, or a command whose test scope cannot be determined
When an agent runs the test command
Then the command is allowed and is not blocked by an error from the gate

### AC-24: Policy command shows the coverage found
Given a project whose pull request workflows run tests
When the user runs `auto verify policy`
Then the output lists which CI jobs cover which tests
And it says the gate is on
And it explains how to override the gate, including `AUTOPUS_TEST_REASON`

### AC-25: Policy command reports a gate that is off
Given a project with `hooks.test_gate: false`, or a shell with `AUTOPUS_TEST_GATE=off`
When the user runs `auto verify policy`
Then the output says the gate is off

### AC-26: Policy command with no coverage
Given a project with no pull request workflow that runs tests
When the user runs `auto verify policy`
Then the output shows that no CI job covers the project's tests

### AC-27: CI report names slow steps and proposes a fix
Given a project with CI run history that contains slow jobs
When the user runs `auto ci report`
Then the output names the slowest steps inside the jobs
And every finding in the output is accompanied by a proposal

### AC-28: CI report never edits a workflow
Given a project with workflow files and CI findings to report
When the user runs `auto ci report`
Then the content of every workflow file is identical before and after the command
