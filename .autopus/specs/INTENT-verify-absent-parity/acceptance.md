<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Absence is proven when the control hits and the target does not
Given a detector command, a control input that contains the searched-for thing, and a target that does not contain it
When the user runs `auto verify absent` with the detector, the control and the target
Then the command exits with the "absent (proven)" exit code, and the output says the control produced a hit and the target is absent

### AC-2: Presence is reported when the target hits
Given a detector command, a control that contains the searched-for thing, and a target that also contains it
When the user runs `auto verify absent` with the detector, the control and the target
Then the command exits with the "present" exit code, which differs from the "absent" exit code, and the output says the target is present

### AC-3: A control with no hit fails loudly and the target is not checked
Given a detector command that is broken (for example, it reads the wrong jq path and always prints nothing), and a control that does contain the searched-for thing
When the user runs `auto verify absent` with that detector, the control and a target
Then the command exits with the "control-failed" exit code, which differs from both the "absent" and "present" codes, stderr names the control that produced no hit and says the detector is broken, no absent or present verdict is printed for the target, and any side effect the detector would produce on the target does not occur

### AC-4: At least one control is required
Given a detector command and a target
When the user runs `auto verify absent` without any control
Then the command exits non-zero with a usage error that says at least one control is required, the exit code is not the "absent" code, and the detector is not run on the target

### AC-5: Every control must produce a hit
Given a detector command and two controls, where the detector hits on the first control but not on the second
When the user runs `auto verify absent` with both controls and a target
Then the command exits with the "control-failed" exit code, stderr names the second control as the one that failed, and no verdict is printed for the target

### AC-6: Hit rule "non-empty stdout" is the default and is shown in the output
Given a detector that prints text when it finds a match and prints nothing otherwise
When the user runs `auto verify absent` without choosing a hit rule
Then a run that prints any text to stdout counts as a hit, a run that prints nothing counts as no hit, and the output names the hit rule that was used

### AC-7: Hit rule "exit code" can be chosen
Given a detector that exits 0 on a match and exits non-zero otherwise (for example `grep -q`), with nothing printed to stdout
When the user runs `auto verify absent` with the exit-code hit rule selected
Then a run of the detector that exits 0 counts as a hit, a run that exits non-zero counts as no hit, and the output names the exit-code hit rule

### AC-8: Hit rule "count > 0" can be chosen and rejects output that is not a number
Given a detector that prints a count (for example `jq '.proposals | length'`)
When the user runs `auto verify absent` with the count hit rule selected
Then output `3` counts as a hit and output `0` counts as no hit, and output that is not a number (for example `null` or empty) causes a non-zero error exit that is not the "absent" code, with a message showing what the detector printed

### AC-9: Detectors run in a fixed shell, not the user's shell
Given a user whose login shell is zsh, and a detector `v="a b"; set -- $v; echo $#` that depends on POSIX word-splitting
When the user runs `auto verify absent` with that detector
Then the detector sees the value split into 2 words, as POSIX shells do, and not 1 as zsh does, and the help text names the fixed shell that detectors run in

### AC-10: Detector runs that exceed the timeout cannot produce an "absent" verdict
Given a detector that never finishes (for example `sleep 1000`) and a short timeout
When the user runs `auto verify absent` with that detector
Then the run stops once the timeout has passed. A timeout on a control exits with the "control-failed" code, a timeout on the target exits non-zero with an error that is neither the "absent" nor the "present" code, and in both cases the message says a timeout happened

### AC-11: The timeout can be overridden
Given a detector that takes about 5 seconds to finish
When the user runs `auto verify absent` with a timeout longer than 5 seconds set on the command line
Then the detector finishes and the normal absent or present verdict is reported, and `auto verify absent --help` shows the default timeout and how to change it

### AC-12: Help documents the hit rules and exit codes
Given the harness is installed
When the user runs `auto verify absent --help`
Then the output lists each hit rule (non-empty stdout, exit code, count > 0), the default rule, and the exit-code value for absent (proven), present, control-failed and usage or timeout errors

### AC-13: Implementation checklist item 4 tells agents to use the command
Given the harness's implementation checklist
When the user reads checklist item 4
Then its text says to use `auto verify absent` with a positive control for any "nothing found" or zero-count check

### AC-14: The verify skill docs describe the command
Given the verify skill documentation
When the user reads it
Then it describes `auto verify absent`, including the detector, control and target arguments, the hit rules, the exit codes, and at least one example run with a control

### AC-15: The rule-version staleness notice appears on every platform with a prompt-submit or session-start hook
Given the harness is installed on a supported platform (claude-code, codex, antigravity-cli/agy, opencode, omp or gemini) that offers a prompt-submit or session-start hook, and the rules installed in the project are an older version than the harness's current rules
When the user starts a session or submits a prompt on that platform
Then the platform's hook configuration written by the harness registers `auto rules sticky`, and the same staleness notice that Claude Code shows appears in the session

### AC-16: The staleness notice still works on Claude Code
Given the harness is installed on Claude Code and the project's rules are stale
When the user submits a prompt
Then the staleness notice appears, as it did before this change

### AC-17: Platforms with no hook for the notice are documented and do not claim support
Given a supported platform that has no prompt-submit or session-start hook
When the user reads the doc that lists platform capabilities
Then that platform is marked as not supporting the staleness notice, with the reason (no such hook exists), and the harness's installed configuration for that platform does not register `auto rules sticky`

### AC-18: OpenCode either gets the Stop gate or the doc explains precisely why not
Given the harness is installed on OpenCode
When the user checks OpenCode's installed harness configuration and the platform capabilities doc
Then either (a) the configuration registers `auto verify stop` on OpenCode's real session-idle/stop event, the agent going idle triggers the same gate behavior as on Claude Code, and the doc lists OpenCode as supporting the Stop gate, or (b) the doc lists OpenCode as not supporting the Stop gate, names the OpenCode version checked, and states which event is missing or why the available event cannot serve as a Stop gate

### AC-19: The Stop gate on other platforms is unchanged
Given the harness is installed on Claude Code, Codex, agy or omp
When the agent stops with unverified work
Then `auto verify stop` behaves as it did before this change
