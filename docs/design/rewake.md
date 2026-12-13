# Rewake after a background run (`auto verify rewake`, `auto verify teammate-idle`)

On 2026-12-09 lead sessions and agent-team teammates started a long background run (`auto disk lease … -- cargo
test`), ended the turn with "waiting for the build; I'll continue when it finishes", and sat idle for hours after
the run had ended, until a person or the lead pinged them. The waiter gate
in `auto verify stop` blocks a promise with nothing in flight, but here something was in flight, and the wake
that should have followed it did not arrive. Teammates also never reach the gate: their turn end runs
`SubagentStop`, not `Stop`.

## Decided

| Decision | Why |
| --- | --- |
| A second Claude Code Stop handler, `auto verify rewake`, with `"asyncRewake": true` and `"timeout": 3600`, next to the synchronous `auto verify stop` | Claude Code 2.1.322 runs an `asyncRewake` command hook in the background and wakes the model when it exits 2, with stderr as the message. An async hook is killed at its `timeout` (600 s when none is set), so the timeout is explicit and the wait ends two minutes before it. |
| It returns at once when Claude Code would run it in the foreground: hooks of `claude -p` without streaming input see `CLAUDE_CODE_SESSION_ATTENDED=0` and `CLAUDE_CODE_ENTRYPOINT=sdk-cli`; an SDK, MCP or GitHub Action entrypoint or an unattended session skips it too | 2.1.322 backgrounds an `asyncRewake` hook only when the session is interactive or has streaming input (`e.async\|\|e.asyncRewake&&(interactive\|\|hasStreamingInput)`); otherwise it runs synchronously under its 3600 s timeout, and `claude -p` would sit through the whole wait (found in review by running `claude -p` against a mock API: 124 s instead of 1 s). |
| It arms only when the turn leaves something to wait on and nothing scheduled: a `background_tasks` entry of type shell, monitor, subagent or workflow, or `pendingPromise(last_assistant_message)`; or teammates in flight (below); and `session_crons` empty | A scheduled wakeup already wakes the session. Teammates usually report through messages, so they are watched on the slower team rule only. Claude Code's own housekeeping tasks end without needing the agent. |
| Ownership by a per-session marker `<inflight dir>/<session_id>.rewake` holding a random nonce, written through `pkg/privatedir`; the wait polls it every 30 s (a tenth of the wait when shorter) and ends at once when it holds another nonce or is gone | Each stop starts a new hook process. The newest stop owns the wake: if the completion notification did wake the session, its next stop takes the marker over, so the old wait exits 0 and nothing is sent. A stop with nothing in flight removes the marker. |
| While waiting, a user or assistant entry of the main session appended to the transcript after the stop (a prompt, a task notification, a reply or tool call) ends the wait with exit 0 | The session woke up, and its next stop decides again. The modification time alone cannot say so: in measured transcripts most foreground Bash calls of five minutes or more wrote nothing after their first ten seconds, so a session busy on a long test would have been woken mid-turn. Hook attachments and system entries do not count. |
| Wait `AUTOPUS_REWAKE_MINUTES` (default 20, at most 50; `AUTOPUS_REWAKE_AFTER` takes a Go duration). At the deadline, a transcript modified in the last two minutes still postpones in two-minute steps until the hard stop (58 min), where it exits 0 | Other writes (hooks, attachments) mean the session is not idle yet. |
| Exit 2 writes one message in `language.ai_responses` (ko or en) naming what it waited on (task labels as in the in-flight record, or the promise) and telling the agent to check whether it finished: act on the result, or leave a real waiter, or end the turn saying what remains | The hook cannot know whether the run finished; the agent can. |
| One wake per set of work: the key (sorted task ids, or the clause the promise stands in, which also labels it: "Waiting for the Railway deploy") of a wake is kept in `<session_id>.rewoke`; a stop with the same key does not arm again until a stop with nothing in flight clears it | A dev server or a forever-running monitor would otherwise wake the session every 20 minutes. |
| A user or assistant entry stamped before the stop does not end the wait (#482) | Claude Code writes the transcript in 100 ms batches, so the stopped turn's own last reply often lands after the hook measured the file. Counting it ended the wait at its first poll: a live lead session was not woken once in the following day. An entry without a readable timestamp still counts. |
| While teammates are in flight, whatever else is, the same wait also checks them from `AUTOPUS_REWAKE_TEAM_MINUTES` (default 10) on, every two minutes, with the statusline's judgment (`teammateState`, #465): the lead is woken only for a teammate whose turn ended normally on a run it started that ended more than two minutes ago and whose result its own transcript never got (a queue removal in the lead's transcript does not count: the notification can be handed over and still never reach the idle teammate); a teammate stopped by an API error or with an unanswered tool result is left to the statusline. The watch lives inside one hook run, so it ends at the hard stop (58 min); the next stop of the lead starts a new one. The guard is its own file, `<session_id>.rewoke-team`, keyed at the wake by the stalled teammates and their transcripts' modification times, and cleared by a stop with no teammates | A teammate idle on its own background run whose completion notification Claude Code never handed over (#482: queued in the lead's transcript, never removed) has no waker: no hook fires for it, and a message from the lead is what wakes it. Judging by transcript silence alone woke the lead for finished teammates (they stay `running` for days), for teammates in a long foreground call, and for the lead's own subagents; a separate guard keeps a forever-running monitor's guard from switching the team watch off; keying at the wake keeps one wake per stall. |
| `auto verify teammate-idle` on `TeammateIdle`: it reads the teammate's own transcript, `<transcript_path minus .jsonl>/subagents/agent-<agent_id>.jsonl` (all sidechain entries) for an in-process teammate; `transcript_path` only when the payload has no `agent_id` (with one, that path is the lead's transcript, so a missing teammate file means no judgment); when the last assistant text of the turn is a pending promise and the turn left no waiter (`turnHasWaiter`), it exits 2 with the reason on stderr | The payload has `session_id`, `transcript_path` (the session's), `cwd`, `agent_id`, `agent_type`, `teammate_name`, `team_name`, but no last message and no background tasks. Exit 2 shows stderr to the teammate and keeps it working. |
| Loop guard: at most one block per distinct last message (sha256) and three per teammate per hour, kept in one file per teammate, `<session_id>.<16 hex of sha256(agent_id)>.teammate`, so teammates going idle together do not overwrite each other's guard; a state it cannot write blocks nothing | A teammate that cannot follow up must still be able to go idle. |
| Every error, unknown dialect (Codex `turn_id`), invalid session id, missing transcript exits 0. `AUTOPUS_REWAKE=off` turns the rewake off, `AUTOPUS_WAITER_STOP=off` the teammate check (the same switch as the waiter gate) | A hook failure must never become a wake or a block. |
| Both hooks are generated for Claude Code only, when the verification gate is (`hooks.verify_stop`); the in-flight pruning removes their state files after a week | Codex, Antigravity, OpenCode and omp have neither `asyncRewake` nor `TeammateIdle`. |

## Rejected

- **Polling Claude Code internals** (its task files, process table or a background task's output file) to see
  whether a run ended. Undocumented, differs between versions, and the wake still needs a hook to deliver it;
  the transcript mtime is the only internal signal used, and only to avoid waking a session that is busy.
- **Relying on task notifications alone.** That is the behavior that failed: either the notification did not
  reach the idle agent or it was not acted on, and which one is up to Claude Code. The rewake is the workaround; it does nothing when the notification does
  work, because the session's next stop takes the wake over.
- **Blocking the teammate's idle without a loop guard.** A teammate that cannot act (the lead must answer first)
  would be sent back on every idle, forever. One block per message and three per hour bound it.
- **Waking the idle teammate directly** (an asyncRewake `TeammateIdle` hook, or writing its inbox file). The rewake
  enqueues on the same queue that already failed to hand the teammate its task notification, and the inbox is an
  undocumented Claude Code file; a lead's SendMessage is the path that was seen to work.
- **Waking at a fixed time whatever happens.** Without the marker an old wait would fire after the session had
  long moved on; without the activity check it would interrupt work in progress.

## Codex Stop and SubagentStop

Codex CLI 0.177.4 was run with a local mock Responses provider. The parent Stop and a spawned child's SubagentStop
both supplied `last_assistant_message`, `turn_id` and `stop_hook_active`. A JSON block on the first stop continued
each agent and the next payload had `stop_hook_active: true`. SubagentStop's `transcript_path` is the parent's,
so direct `exec_command` checks use only `agent_transcript_path` for the child. A missing turn boundary in the
bounded rollout tail disables command detection. A promise can still be checked from the hook payload.

This is a synchronous fallback. The agent must verify the condition and act on the result or report the blocker.
A native wait timing out provides no evidence of completion. No hook here can deliver a delayed wake, inspect
another worker's private message queue or guarantee that a stopped child will resume hours later. The Claude Code
`asyncRewake` and TeammateIdle handlers remain Claude-only. `AUTOPUS_VERIFY_STOP=off` or `AUTOPUS_WAITER_STOP=off`
skips the Codex waiter and still permits marker cleanup.
