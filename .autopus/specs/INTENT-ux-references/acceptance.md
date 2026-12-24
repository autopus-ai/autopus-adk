<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Two real references cover a new screen
Given a project with the default ux.gate setting and a new screen file, and a record that names that screen
When the agent records 2 references for it, each with a different URL, a different readable screenshot saved in `.autopus/ux/<id>/refs/`, what was observed, the pattern taken, why, and how it is adapted to the project's design system, and then runs `auto verify stop`
Then the UX gate does not block and no approval is requested

### AC-2: New screen without any record is blocked
Given ux.gate is not set and a new screen file exists that no record, waiver or exemption comment covers
When `auto verify stop` runs
Then the stop is blocked and the output names the screen file and says that 2 references are needed

### AC-3: One reference is not enough
Given a new screen file whose record holds exactly 1 reference with a URL and a readable screenshot
When `auto verify stop` runs
Then the stop is blocked and the output names the screen as lacking its 2 references

### AC-4: Text-only references are recorded but do not count
Given a new screen file whose record holds 1 reference with a readable screenshot
When the agent adds a reference without a screenshot and runs `auto verify stop`
Then the text-only reference is saved in the record, and the stop is still blocked for that screen

### AC-5: Two references with the same URL count once
Given a new screen file and a record that names it
When the agent supplies 2 references with the same URL and different screenshots, and runs `auto verify stop`
Then the stop is blocked because the screen does not have 2 different references

### AC-6: Two references with the same screenshot count once
Given a new screen file and a record that names it
When the agent supplies 2 references with different URLs and the same screenshot image, and runs `auto verify stop`
Then the stop is blocked because the screen does not have 2 different references

### AC-7: Missing or unreadable screenshot is rejected when recorded
Given a started record
When the agent records a reference that points to a screenshot that does not exist or cannot be read as an image
Then the command exits with a non-zero code, the output says the screenshot is the problem, and the reference is not added to the record

### AC-8: Missing explanation is rejected
Given a started record and a reference with a URL and a readable screenshot
When the agent records it without one of these: what was observed, the pattern taken, why, or how it is adapted to the project's design system
Then the command exits with a non-zero code, the output names what is missing, and the reference is not added to the record

### AC-9: Each screen needs its own 2 references
Given one record that names two new screens, with 2 valid references for the first screen and none for the second
When `auto verify stop` runs
Then the stop is blocked, and the output names the second screen and not the first

### AC-10: The bound of 8 references stays
Given a record that holds 8 references and in which every named screen already has 2 that count
When the agent records a ninth reference
Then the command exits with a non-zero code, the output states the limit of 8, and the record still holds 8 references

### AC-11: The bound never stops a screen from reaching 2
Given a record that already holds 8 references and names a screen with fewer than 2 that count
When the agent records valid references for that screen until it has 2, and runs `auto verify stop`
Then those references are saved and the UX gate does not block that screen

### AC-12: Largely rewritten screen at the boundary is blocked
Given an existing screen file that no record covers, changed so that it has exactly 60 added lines and is 120 lines long
When `auto verify stop` runs
Then the stop is blocked and the output names the screen file

### AC-13: Fewer than 60 added lines is not blocked
Given an existing screen file that no record names, changed so that it has 59 added lines that make up more than half of the file
When `auto verify stop` runs
Then the UX gate does not block

### AC-14: Added lines below half of the file are not blocked
Given an existing screen file that no record names, changed so that it has 60 added lines and is 121 lines long
When `auto verify stop` runs
Then the UX gate does not block

### AC-15: Whitespace-only changes are ignored
Given an existing screen file that no record names, in which 60 or more lines making up at least half of the file changed only in whitespace
When `auto verify stop` runs
Then the UX gate does not block

### AC-16: Any change to a screen named by a started record is blocked until researched
Given a started record that names an existing screen and has fewer than 2 references that count for it
When a small edit is made to that screen and `auto verify stop` runs
Then the stop is blocked and the output names the screen

### AC-17: Components, tests and stories are not blocked
Given a change that adds only new component, test and story files, with no record
When `auto verify stop` runs
Then the UX gate does not block

### AC-18: Warn mode reports without blocking
Given ux.gate is `warn` and a new screen file has no covering record
When `auto verify stop` runs
Then the output warns about the screen and its missing references, and the UX gate does not block the stop

### AC-19: Off mode does nothing
Given ux.gate is `off` and a new screen file has no covering record
When `auto verify stop` runs
Then the UX gate neither blocks nor prints a warning about the screen

### AC-20: A waiver with a reason lifts the block
Given a new screen file that is blocked for missing references
When `auto ux waive` is run for it with a reason and `auto verify stop` runs again
Then the UX gate does not block that screen, and the reason is saved with the waiver

### AC-21: A waiver without a reason is refused
Given a new screen file that is blocked for missing references
When `auto ux waive` is run without a reason and `auto verify stop` runs again
Then the waive command exits with a non-zero code and says a reason is needed, and the stop is still blocked

### AC-22: An exemption comment with a reason lifts the block
Given a new screen file without a covering record that contains an `autopus:ux-exempt <reason>` comment
When `auto verify stop` runs
Then the UX gate does not block that screen

### AC-23: An exemption comment without a reason does not lift the block
Given a new screen file without a covering record that contains `autopus:ux-exempt` with no reason after it
When `auto verify stop` runs
Then the stop is blocked and the output names the screen file

### AC-24: A fresh clone is not blocked by absent screenshots
Given a screen covered by a record with 2 references that were accepted when recorded, in a fresh clone where the screenshot files are absent
When `auto verify stop` runs with a change to that screen
Then the UX gate does not block that screen

### AC-25: Screens approved with an earlier version stay covered
Given a record in which a screen was approved with an earlier version and which has no references with screenshots
When that screen is changed and `auto verify stop` runs
Then the UX gate does not block that screen

### AC-26: Annotation and approval commands are gone
Given the updated harness is installed
When `auto ux serve`, `auto ux notes`, `auto ux approve` or `auto ux start --choice` is run
Then each exits with a non-zero code and reports an unknown command or option, no browser overlay opens, and the `auto ux` help lists none of them

### AC-27: Screenshots are shown in the chat and nothing waits
Given the updated ux-first skill is installed
When a user reads its instructions
Then they tell the agent to show screenshots as images in the chat and take comments there, and they contain no step that waits for an approval or uses the browser annotation overlay

### AC-28: References are researched without being asked
Given the updated harness is installed in a project
When a user reads the always-on autonomy rule
Then it tells the agent to research references on its own before writing UI code for any design work

### AC-29: Metrics count researched records, waivers and blocks
Given a project with 1 record whose screen has 2 references that count, 1 waiver, and 1 stop blocked by the UX gate
When `auto harness metrics` runs
Then the output shows 1 researched record, 1 waiver and 1 block for the UX step
