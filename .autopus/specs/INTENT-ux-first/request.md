Add a UX-first step to the harness so new screens and user flows are researched and prototyped before they are implemented.

Problem: UI work goes straight to code without researching references or previewing the UX; screens end up rebuilt after a later redesign audit. Today the harness has UX tooling only after implementation.

Decided:
1. Scope: only NEW screens / user flows (and explicitly started UX work), not small UI edits. Token cost matters: research runs once per feature with a bounded number of references (at most 8) and one prototype (plus at most 2 variants).
2. Strength: BLOCK. In scope, UI implementation without an approved prototype is blocked by the Stop hook (auto verify stop), with guidance to make the prototype first. A deliberate exemption is possible but recorded with a reason and visible in auto harness metrics.
3. Feedback: annotate directly on the HTML. A local server serves the prototype with an injected overlay: the person clicks an element, writes a note (stored with a robust selector + text snippet), and an Approve button records approval. The agent reads open notes and makes the next revision.
4. Prototype: local static HTML using the project's design tokens (DESIGN.md / auto design context).

Build: an `auto ux` command group: start <id> --flow, refs <id> (record references), serve <id> (127.0.0.1 only, random port, overlay injected at serve time and never written into the prototype file), notes <id> (open notes for the agent), approve (from the browser button; CLI approve only when stdin is an interactive terminal so a non-interactive agent cannot self-approve; hooks are not a security boundary), status, waive <id> --reason.
State under .autopus/ux/<id>/: brief.md (flow, references table with source URL, pattern taken, why), refs/ (screenshots, not committed by default), proto/ (index.html + variants), notes.jsonl, approval.json with sha256 of every prototype file; any later change to the prototype invalidates approval.
A reference-research skill for every platform: use a Mobbin MCP server if configured, otherwise web search plus Playwright screenshots of public pages; record each reference with auto ux refs; within the bounds.
Scope detection is deterministic: a change adds a new screen file (framework-aware defaults for Next.js, React Router, SvelteKit, Vue, Flutter, SwiftUI, Android Compose, and dirs named screens/pages/views/routes; config ux.screen_globs overrides) or an active auto ux start record exists. Modified existing screens are out of scope unless started explicitly. Component, test and story files are not screens.
Gate in auto verify stop: an in-scope change with no valid approval covering it blocks with guidance; exemption via auto ux waive or an `autopus:ux-exempt <reason>` comment in the new screen file. Config ux.gate: block|warn|off, default block for projects with a UI; projects without a UI are unaffected. Cheap: no network, no model call.
Metrics: prototypes, revisions, approvals, waivers and blocks in auto harness metrics.
