<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Every injected rule shows its generation version
Given the harness has generated its rules and agent definitions
When a new session starts and the harness injects those rules and agent definitions
Then each injected rule and agent definition shown in the session includes the version it was generated from

### AC-2: A session warns when its rules are older than the current files
Given a session loaded rules and agent definitions from generation version A at startup
When the rule or agent definition files on disk are regenerated as version B during that session
Then the harness shows a notice that this session's rules are out of date and that the user should start a new session, and the notice names both versions A and B

### AC-3: No staleness notice when versions match
Given a session loaded rules and agent definitions at the same generation version as the files currently on disk
When the harness checks rule versions during the session
Then no out-of-date notice and no mixed-version warning is shown

### AC-4: A session warns when rules of different versions are mixed
Given a session has already loaded rules at generation version A
When rules at a different generation version B are loaded into the same session (for example, because the working directory is an old checkout)
Then the harness shows a warning that rules of different versions are mixed in this session, and the warning names each version and where its rules came from

### AC-5: The user can see which model the reviewer runs on
Given an independent review is configured or has run in the current session
When the user checks the reviewer's configuration or reads the review result
Then the output shows the model the reviewer actually ran on (for example, Fable or Opus)

### AC-6: Suggestion approval and rejection rates are measured
Given auto context and capability-debt suggestions were made in real sessions and the user approved some and rejected others
When the user views the field metrics
Then the output shows the number of suggestions approved and rejected, and the approval and rejection rates, for auto context and for capability debt

### AC-7: False-positive blocks are counted
Given auto context or capability-debt blocks happened in real sessions, and some of them were lifted by a declaration
When the user views the field metrics
Then the output shows the total number of blocks and the number counted as false positives, and every block lifted by a declaration is counted as a false positive

### AC-8: Retired facts are counted
Given facts were retired during real sessions
When the user views the field metrics
Then the output shows how many facts have been retired

### AC-9: Metrics add up across sessions
Given field metrics were recorded in one session
When another session records more suggestions, blocks or retirements and the user views the field metrics
Then the counts include events from both sessions, not only from the latest one

### AC-10: Metrics with no events show zero, not an error
Given no suggestions, blocks or retired facts have been recorded yet
When the user views the field metrics
Then the command succeeds with exit code 0 and shows zero counts, with rates marked as not available instead of a division error

### AC-11: The changes are shipped in a release
Given the version warnings, the reviewer-model display and the field metrics are complete
When the release is published
Then the new release version is available, and its release notes list the version-mixing warnings, the reviewer-model display and the field metrics
