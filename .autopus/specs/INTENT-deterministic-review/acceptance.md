<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

> 2026-11-30: #390 (a second review of the fixes) was closed after Pilot C v6, measured again on a quiet machine,
> scored 31 of 56 with it and without it (v5) and took 18% longer. AC-3, AC-4, AC-5, AC-7, AC-8 and AC-9 asked for
> that second review; they are replaced by AC-3 and AC-7 below, which state main's one-review policy.

### AC-1: The first review is requested when the current change has no review
Given a session where the change since the last user turn or commit passes build and tests, and the session record has no independent review after that point
When the agent stops and `auto verify stop` runs for the first time in the session
Then the Stop hook blocks the stop, and its verification-round text tells the agent to run the first independent review, without asking the agent to count reviews itself

### AC-2: Review is skipped when the change is already approved and unchanged
Given a session record for the current change with one independent review whose last verdict is APPROVE, and no file edits after that review
When the agent stops and the Stop hook issues the verification round
Then the round text says to skip the review because the change is already approved and nothing has changed, and it does not ask for another independent review

### AC-6: Only reviews after the last user turn or commit are counted
Given a session record with two independent reviews before the most recent user turn (or before the most recent commit), and no review after it, for a change that passes build and tests
When the agent stops and the Stop hook issues the verification round
Then the round text tells the agent to run the first review, so the earlier reviews do not count toward this change

### AC-10: An APPROVE in the round session causes no extra block
Given a session that has already received its verification round, in which the independent review returned APPROVE and no edits followed
When the agent stops
Then the Stop hook does not block the stop

### AC-11: An unreadable session record falls back to the current text instruction
Given a session whose record file is missing or cannot be read, for a change that passes build and tests
When the agent stops and the Stop hook runs
Then the Stop hook does not exit with an error and does not block because of an error, and its verification-round text is the current text instruction that tells the agent to count its own reviews (at most two per change; skip if approved and unchanged; review the fixed diff again after a fix)

### AC-12: A session record in an unknown format falls back to the current text instruction
Given a session record whose content is in a format the hook does not recognize, such as malformed lines or an unfamiliar entry structure
When the agent stops and the Stop hook runs
Then the Stop hook does not exit with an error, and it gives the current text-instruction round instead of a code-decided result

### AC-13: A large session record does not noticeably slow the Stop hook
Given one session with a very large record (for example, tens of megabytes of earlier history) and one with a small record, both with the same current change
When the Stop hook runs on each
Then the wall-clock time on the large record is about the same as on the small one, does not grow in proportion to the record's total size, and both runs give the same decision

### AC-3: After a review, the round says not to start another, fixed or not
Given the current change had one independent review, and the agent may have edited it since
When the verification round arrives
Then the round text says the change already had its review and not to start another; if the review asked for changes and nothing was edited since, it says to make them first

### AC-7: After the round, fixes to what the review asked for cause no extra block
Given a session that already had its round, whose review asked for changes, and the agent fixed them
When the agent stops
Then the Stop hook does not block it for another review
