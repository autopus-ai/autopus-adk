<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: A running task shows an animated in-progress indicator
Given the last Stop hook recorded one or more background tasks that are still running
When the Claude Code status line is drawn several times in a row while those tasks keep running
Then the in-progress segment shows the running count (for example `N 진행 중`), and its indicator changes from one draw to the next, so it visibly moves instead of staying a fixed `⏳`

### AC-2: A task that stopped is not counted as in progress
Given the last Stop hook recorded three background tasks, all three have stopped running, and none of them sent a result notification
When the status line is drawn
Then the status line does not show `3 진행 중` or any other in-progress count for those tasks, and it shows no animated in-progress indicator

### AC-3: A stopped task is shown as stalled, apart from running tasks
Given the last Stop hook recorded background tasks and at least one of them has stopped running without sending a result notification
When the status line is drawn
Then the stopped tasks appear in their own segment with a stalled label and count (for example `N 멈춤`), that segment does not animate, and they are not added to the in-progress count

### AC-4: A mix of running and stopped tasks is counted correctly
Given the last Stop hook recorded three background tasks, two still running and one stopped without sending a result notification
When the status line is drawn
Then the in-progress segment shows `2 진행 중` with the animated indicator, and the stopped task is shown only as stalled (count 1), not as in progress

### AC-5: The stalled check is redone on every draw, not only at the last Stop
Given the status line showed a task as in progress, and that task stopped running after the last Stop hook ran
When the status line is drawn again, with no new Stop hook run in between
Then that task is no longer counted in the in-progress segment and is shown as stalled

### AC-6: No segment when nothing was recorded
Given the last Stop hook recorded no background tasks
When the status line is drawn
Then neither the in-progress segment nor a stalled segment appears

### AC-7: The 24-hour display limit still applies
Given the last Stop hook recorded background tasks more than 24 hours ago
When the status line is drawn
Then neither the in-progress segment nor a stalled segment appears for those tasks, whether they are running or stopped
