# UX first: references before a screen is designed (`auto ux`)

Acceptance criteria: `.autopus/specs/INTENT-ux-references/` (they replace `.autopus/specs/INTENT-ux-first/`).

The first version (2026-12-06) asked for an HTML prototype that a person annotated and approved in a local browser
page. On 2026-12-24 the user dropped that step: Claude Code and Codex show images in the chat, so the person looks
and comments there. The same decision made references the requirement, because screens designed with them were much
better than screens designed without. The old gate only warned about missing references and blocked on the approval.

| Decision | Why |
| --- | --- |
| `serve`, `notes`, `approve`, `--choice`, the prototype hashes and the local server are removed, not deprecated | Two ways to comment on a design is one too many, and a local server that writes project files is attack surface without a user. An unknown `auto ux` subcommand is an error, so a session with the old skill notices. |
| The agent researches without being asked; the sticky autonomy rule and the root document say so | The Stop hook runs after the screen exists. References help only before the design, so the instruction has to be in context at the prompt. The gate catches a session that skipped it. |
| Every screen needs 2 references to product UI, with different URLs and different images; one may serve several screens | One reference is a copy; two force a comparison. More is the agent's choice, up to 8 a record (the token bound). |
| A product reference needs a screenshot that decodes, what was seen, the pattern, why, and the adaptation, or recording fails | An advisory warning was ignored. The image is the evidence that the UI was looked at and is what the finished screen is compared with. |
| The image is checked when the reference is recorded and its sha256 is kept in `refs.jsonl` | Screenshots are not committed (they are other products' work), so a check at stop time would block every fresh clone. It also keeps image decoding out of the Stop hook. |
| At 8 references, one that brings a screen closer to its 2 is still accepted | Otherwise text references could fill the record and leave the gate impossible to satisfy. |
| Scope: new screen files, files a started record names, and a rewrite of an existing screen (60 added lines or more, making up at least half of the file, whitespace ignored, renames followed) | "Always when designing" includes redesigns; small edits stay free because the research costs tokens. The rewrite rule is a size heuristic: a large mechanical change needs a waiver. |
| Screens approved by an earlier version stay covered (`approval.json` is read, never written) | An update must not reopen screens that are already built. |
| Screen detection is file-name and directory rules per framework; `.js`/`.ts` count only when the nearest `package.json` declares a UI framework; `ux.screen_globs` replaces the defaults | Deterministic and cheap enough for the Stop hook (no network, no model). |
| The gate blocks at most 3 times a session (`ux.gate: block`, the default); `warn`, `off` and `AUTOPUS_UX_STOP=off` as before | The hook must never loop. |
| A waiver or `autopus:ux-exempt` needs a reason and is counted | The reason is what makes an exemption reviewable. |
| Metrics: researched records, waivers and blocks, each once per key | Blocks and waivers next to researched records show whether the rule works before the gate has to. |

Rejected: a pre-edit hook that denies writing a screen file before its references exist (every platform's edit payload
would need it, and the rule plus the Stop gate has to be measured first); judging design quality in the gate (it
needs a model); committing screenshots (copyright); several research passes or provider debates (token cost).

Known limits: the gate sees that references were recorded, not that the design used them; an agent can record them
after the fact. A new visual component is covered by the rule and the skill only, since component files are not
screens. A screen committed mid-session is no longer new against HEAD, as with the other Stop gates.
