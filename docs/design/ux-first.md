# UX first: research and an approved prototype before a new screen (`auto ux`)

Acceptance criteria: `.autopus/specs/INTENT-ux-first/`. The harness had UX tooling only after implementation
(DESIGN.md, `auto design`, the visual checks, frontend-verify). In one product a chat surface was built first and a
redesign audit (competitor analysis, an IA draft) came after, so the screens were rebuilt. Nothing asked for
references or a preview before the code.

The intent questions were answered from the decisions the user had already made: Q1 the record must be linked to the
screen (approvals list screen globs), Q2 approval is allowed with open notes, Q3 an exemption needs a reason, Q4 more
than 2 variants refuses approval, Q5 a revision is a prototype change after open notes were read.

| Decision | Why |
| --- | --- |
| Scope is NEW screen files (added against HEAD) and files matching an explicitly started record; an edit to an existing screen is out of scope | The user's decision: token cost matters, so small UI edits get no research round. A started record is the person saying "this is UX work". |
| Screen detection is file-name and directory rules per framework, no parsing: Next.js `app/**/page.*` and `pages/**` (not `_*`, not `pages/api`), route modules under `routes/`, SvelteKit `+page.svelte` only, Vue/Svelte files under `pages`/`views`/`routes`/`screens`, Flutter `*_screen.dart`/`*_page.dart`, SwiftUI `*Screen.swift` and `*View.swift` under `Screens/`, Compose `*Screen.kt`, server templates under `views`/`pages`; `.js`/`.ts` count only when the nearest `package.json` declares a UI framework | Deterministic and cheap enough for the Stop hook (no network, no model). `.js`/`.ts` alone are not UI: an Express `routes/users.js` is not a screen. Tests, stories, `components/`, partials (`_x`), layouts and `.d.ts` are never screens. |
| `ux.screen_globs` replaces the defaults (test and story files stay excluded) | A project whose screens live somewhere the defaults do not know states it once. |
| "Projects without a UI are unaffected" is by construction: without a screen file or a started record the gate has nothing to judge | A separate UI-presence probe would be a second heuristic that can disagree with the first. |
| The gate blocks (`ux.gate: block`, the default), `warn` reports only, `off` disables; `AUTOPUS_UX_STOP=off` also disables | The user chose BLOCK. A session is blocked at most 3 times by this gate, then it ends with a warning, like the other gates: the hook must never loop. |
| Coverage: a valid approval or a waiver whose screen globs match the file, or `autopus:ux-exempt <reason>` in the new file. A bare marker does not exempt | Q1, Q3. The reason is what makes an exemption reviewable. |
| Approval stores the sha256 of every file under `proto/`; any added, removed or edited file makes it stale; more than 2 variants (`*.html` beside `index.html`) refuses approval | "Any later change invalidates approval" (Q4 for the bound). |
| `auto ux approve` from the CLI only when stdin is a terminal; the browser Approve button is the normal path | A non-interactive agent cannot approve by running the command. This is not a security boundary: an agent can write `approval.json` or POST to the server itself. Hooks steer a cooperative agent; they do not contain a hostile one. |
| The local server binds 127.0.0.1 on a random port, rejects a `Host` other than 127.0.0.1/localhost on that port (DNS rebinding), requires the page's per-run token and a same-origin `Origin` on every POST, serves only regular files under `proto/` through an `os.Root` | The server writes project files, so another web page or a rebinding attack must not reach it. |
| The overlay is injected into HTML responses at serve time and lives in a shadow root; it is never written into `proto/` | The prototype stays plain HTML, and its hashes are what the approval covers. |
| Notes are an append-only `notes.jsonl` (note lines, then resolution lines); a note keeps a CSS selector (id, `data-testid`, else an `nth-of-type` path from the nearest id) and a text snippet | The selector alone breaks when the agent restructures the page; the snippet lets the agent find the element again. |
| References: at most 8 per record, kept in `refs.jsonl` and rendered into a marked block of `brief.md`; text outside the markers is never rewritten | `brief.md` is a document people and agents edit; the CLI owns only its block. |
| `refs/` carries its own `.gitignore` (`*`, except itself): reference screenshots are not committed | Screenshots of third-party products are their owners' copyrighted work; committing them redistributes them to everyone with the repository. The brief keeps the URL and what pattern was taken, which is the reusable fact. |
| The research skill (`ux-first`) uses a Mobbin MCP server when one is configured, otherwise web search and Playwright screenshots of public pages, docs and store listings; one round per feature, at most 8 references, one prototype plus at most 2 variants | The user's token bound. The skill is core because the gate, on by default, points at it. |
| Metrics (`auto harness metrics`): prototypes (records first served), revisions (prototype changed after open notes were read), approvals, waivers (command and exemption comments) and blocks, each counted once per key | The same field-metrics log as the debt blocks, so a waiver is visible next to the blocks it lifted. |
| The UI framework packages come from `detect.WebPackages`, one registry of npm packages with attributes (renders UI, test runner, bundler, QA browser signal, backend, setup display name) that QA's browser signals and the setup scanner's framework names also derive from | The person chose one list over three: the debt ratchet found three lists of the same packages. Each caller's set was pinned by a table test written against the old code before the move. |
| New config key `ux` is never written by `auto init`/`auto update` | Older `auto` binaries reject unknown keys; the defaults apply when the key is absent (the `verify.mutation` precedent). |

Review fixes (one independent review, findings reproduced by execution): `serve` followed a committed
`proto -> ../../..` link and served `.env` and `.git/config` (os.Root follows links that stay inside the root), so
every component down to `proto/` and below is now Lstat-checked; a record without screen globs could be "approved"
while covering nothing, so approval now needs globs, globs are normalized (`./` dropped, absolute and `..` refused)
and status names screens added after approval; test, e2e, fixture, `*Tests` and layout/partial directories were
judged screens; `{{!-- --}}`, `--%>` and Liquid comment closers let a bare exemption marker through, so the reason is
cut at the comment's end and must contain a letter or digit; the page could be framed by another site (now
`X-Frame-Options: DENY`, `frame-ancestors 'none'`); a staged rename of an existing screen counted as new; `.htm`
variants escaped the bound; a repeated identical waiver counted twice.

Rejected: a UI-presence probe over the whole tree (slow on a large repository and redundant); blocking edits to
existing screens (the user excluded small edits); writing the overlay into the prototype (it would change the hashes
and leak into the design); committing screenshots by default (copyright); a CLI approval for non-interactive callers
(an agent would approve its own prototype); several research passes or provider debates (the rejected token-heavy
process).

Known limits: a screen committed mid-session is no longer "new" against HEAD, as with the other Stop gates; the
browser flow is checked with Playwright where it is installed.
