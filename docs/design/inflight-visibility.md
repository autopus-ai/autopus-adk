# In-flight visibility (`auto statusline inflight`, the Stop hook's turn-end line)

Users asked the agent "still working?" 140 times in 5 sessions; 102 of those came while background work was
running and the user could not see it. The fix shows in-flight background work to the user with no model
involvement: the Stop hook records it and prints it, and the statusline shows it between turns.

## Decided

| Decision | Why |
| --- | --- |
| The record is written before the gate runs, the line added after it | The gate can run for minutes; the statusline should show this stop's work meanwhile, and a gate killed by the hook timeout still leaves the record. |
| The Claude Code Stop hook (`auto verify stop`) records `background_tasks` and `session_crons` to `<user cache dir>/autopus/inflight/<session_id>.json` (dir 0700, file 0600, temp file + rename through `pkg/privatedir`) on every stop, also when nothing is in flight (empty arrays) | The Stop payload is the only place Claude Code hands over the task list. Writing the empty set lets the statusline stop showing finished work. |
| Only a session id matching `^[A-Za-z0-9_-]{1,128}$` is recorded; Codex (`turn_id` set) and the agy dialect are not | The id is a file name: `../x` or a slash would escape the directory. Codex and agy report no background tasks. |
| Each task keeps `first_seen` from the previous record for the same id | Elapsed time ("12분") is what tells the user the work is alive; the payload has no start time. |
| Labels are one line, control and format characters removed, at most 80 runes: the command (shell, monitor), `agent_type: description` (subagent), the name (workflow), the description otherwise | The labels reach a terminal through the statusline and the hook message; an escape sequence or bidi override in a command must not. |
| When the stop is not a block and something is in flight, one line goes into `systemMessage` (appended after any note), in `language.ai_responses` (ko or en, default en): `⏳ 진행 중 3개: gh pr checks 434 --watch (12분) · reviewer · 예약 깨우기 1개`; at most three items, then `외 N개` / `+N more` | `systemMessage` is shown to the user and never blocks. A block already sends the agent back to work, so the line would be noise there. |
| `auto statusline inflight` reads the statusLine JSON (or `--session`), prints one segment without a newline, and prints nothing for no record, a record older than 24 h, an empty set, `AUTOPUS_INFLIGHT=off`, or any error; it always exits 0 and only reads | It runs on every statusline refresh: it must be fast and can never break the line. |
| The ADK `.claude/statusline.sh` appends ` │ <segment>` when `auto` is on PATH (`… \| auto statusline inflight 2>/dev/null \|\| true`, backslashes doubled before `printf %b`; only a first line that starts with `⏳ ` is used, because an older `auto` prints its help for the unknown command and exits 0), and its settings entry gets `"refreshInterval": 30` (a value the user set is kept) | Without a refresh the statusline only re-runs on new messages, which is exactly when the user is not waiting. A user-owned statusline command is not changed; in merge mode (`statusline-combined.sh`) the segment shows but has no refresh, since the user's command would run with it. |
| Records unwritten for 7 days are removed at most once per stop, only regular files named like a record, through `privatedir.Remove` (an `os.Root` on the verified directory) | Sessions end without telling anyone; the directory must not grow forever. |
| `AUTOPUS_INFLIGHT=off` turns off the record, the line and the segment | One switch for the whole feature. |

## Rejected

- **Reading tasks from the statusline payload.** Claude Code's statusLine stdin has session, model and context
  data but no background task information.
- **Asking the model to write a turn-end status line.** A rule the model must remember is followed unreliably,
  and the counted questions came from exactly the turns where it said nothing; a hook `systemMessage` is shown
  every time.
- **Polling Claude Code internals** (its process table, transcript tail or task files). Undocumented, changes
  between versions, and costs time on every statusline refresh.
