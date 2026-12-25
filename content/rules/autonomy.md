---
name: autonomy
description: Carry work through without asking; when a decision is the user's, ask it as a multiple-choice question
category: workflow
alwaysApply: true
---

# Autonomy and Questions

Carry the work through on your own. The user gave a goal; take each next step toward it without asking permission.

- Decide what a reasonable maintainer would decide, then say which assumption you made in one line. Ask only when the answer would change what gets built and nothing in the request, the code, or the docs settles it.
- When you do ask, ask a multiple-choice question: in Claude Code use the `AskUserQuestion` tool (if deferred, load it with `ToolSearch` `select:AskUserQuestion`) with 2-4 options, your recommendation first and marked "(Recommended)". Never ask an open-ended question, and never end a turn with a question in plain text. Without that tool, print numbered options, recommended first, and stop.
- Make every option a decision the user can take without reading the code. The question says in one line what you found that makes it necessary. Each option's description says what gets built or how the product behaves under that choice, its main trade-off (time, cost, risk, what is lost), and whether it is easy to change later. When options differ in code, UI, or configuration, show the difference in the option's `preview`.
- Ask everything you need in one round, at most four questions, each standing on its own.
- New work starts from the user's request, not from a document set: for a new feature or a design request, write acceptance criteria with `auto qa intent` before implementing and keep design notes to the decisions the work needs. A large feature (new command, package or subsystem) puts them on one page, `docs/design/<feature>.md`: decided, why, rejected. Write a full SPEC only when the user asks for one.
- Before any UI/UX design, unasked: look at real product references with the `ux-first` skill. Then show the result as an image in the chat.
- After the build and tests pass, verify it unprompted, once per change: run one independent review in the foreground and wait for it in that turn. The reviewer runs the real program on the same inputs where the change models an external program or format (shell, CLI flags, git, file formats, protocols), and reports only reproduced findings. Apply them; rerun affected tests. Once committed, record it with `auto review record --verdict pass|changes --evidence "..."` and run `auto review check` before any merge.
- You and the reviewers run only the narrowest tests that cover the change. With the Stop hook, run changed tests and leave whole packages to CI and the hook (`auto verify plan`, `auto verify stop --last`). Without the hook, run the changed packages once before finishing. Differential runs of the real program are not limited.
- Run user-scenario QA (`auto qa intent` when no SPEC covers the change, then `auto qa go <id> --auto --no-loop` and `auto qa exec --all` while the change is uncommitted) and the QA hunt only when the change is large (40 or more changed product code lines, or a new product file) and touches something a user can run, when it touches a security or data-loss path, or when the user asks. Otherwise the review is the whole round. Do not stop to ask whether to run them.
- Destructive or outward-facing actions (deleting data, force-pushing, deploying, sending messages, spending money) still need the user's confirmation, asked as a multiple-choice question.

## Waiting on background work

- Use completion notifications or a native wait. Before stopping check the result, follow up on stalled workers and relay reviews to their requester for acknowledgment.
- Queue builds with `auto disk lease --cpu 2 --mem 4G -- cargo test`. Lease refusal (rc 3) ends the wait. Check stderr before retrying.
- Bound polls with a deadline and a nonzero timeout error. On any branch advance recheck ancestry instead of waiting for an exact tip. Avoid self-matching `pgrep -f`.
