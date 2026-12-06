<!-- intent_source: request. Written by `auto qa intent` from request.md alone, without the code.
     Record answers with `auto qa intent answer`; scenario generation reads them from questions.json. -->

### AC-1: Start a UX record for a new flow
Given a project with a UI and no existing UX record named "checkout"
When the user runs `auto ux start checkout --flow "guest checkout from cart to confirmation"`
Then the command exits 0, `.autopus/ux/checkout/brief.md` exists and contains the flow text, and the folders `.autopus/ux/checkout/refs/` and `.autopus/ux/checkout/proto/` exist

### AC-2: Record a reference
Given an active UX record "checkout" with fewer than 8 references
When the user runs `auto ux refs checkout` with a source URL, the pattern taken, and why it was chosen
Then the command exits 0 and the references table in `.autopus/ux/checkout/brief.md` has a new row that shows that source URL, pattern and reason

### AC-3: Reference limit of 8
Given an active UX record "checkout" that already has 8 references recorded
When the user runs `auto ux refs checkout` to record a 9th reference
Then the command exits non-zero, the output says the limit of 8 references has been reached, and the references table in `brief.md` still has 8 rows

### AC-4: Reference screenshots are not committed by default
Given screenshots saved under `.autopus/ux/checkout/refs/` in a git repository with default settings
When the user runs `git status`
Then no file under `.autopus/ux/checkout/refs/` is listed as untracked or staged

### AC-5: Reference research skill without a Mobbin MCP server
Given a project with no Mobbin MCP server configured and an active UX record "checkout"
When the agent runs the reference-research skill for "checkout"
Then each reference is recorded through `auto ux refs`, the references in `brief.md` have public web URLs as their sources, their screenshots are in `refs/`, and there are at most 8 references

### AC-6: Reference research skill with a Mobbin MCP server
Given a project with a Mobbin MCP server configured and an active UX record "checkout"
When the agent runs the reference-research skill for "checkout"
Then the references in `brief.md` come from Mobbin, each one is recorded through `auto ux refs`, and there are at most 8 references

### AC-7: Prototype limit of one main file plus 2 variants
Given `.autopus/ux/checkout/proto/` contains `index.html` and 3 variant files
When the user runs `auto ux status checkout`
Then the output reports that the prototype has more than the allowed 2 variants, and the user cannot approve the prototype until it has at most 2 variants

### AC-8: Serve the prototype on loopback only with the overlay
Given `.autopus/ux/checkout/proto/index.html` exists
When the user runs `auto ux serve checkout`
Then the output prints a URL on `http://127.0.0.1:<port>`, a GET of that URL returns HTTP 200 with the prototype page and the injected annotation overlay, a second `serve` run usually prints a different port, and the server does not accept connections on any non-loopback address

### AC-9: The overlay is never written into the prototype file
Given `auto ux serve checkout` is running and someone has opened the page in a browser
When the user compares the sha256 of `proto/index.html` with its value before serving
Then the two values match and the file contains no overlay markup or script

### AC-10: Annotate an element in the browser
Given the served prototype is open in a browser
When the person clicks an element, types a note, and saves it
Then a new line is appended to `.autopus/ux/checkout/notes.jsonl` that contains the note text, a selector for the element, and a snippet of the element's text, and the note is marked open

### AC-11: Agent reads open notes
Given `notes.jsonl` for "checkout" holds 2 open notes and 1 resolved note
When the agent runs `auto ux notes checkout`
Then the command exits 0 and prints only the 2 open notes, each with its text, selector and text snippet

### AC-12: Approve from the browser
Given the served prototype for "checkout" is open in a browser
When the person clicks the Approve button
Then `.autopus/ux/checkout/approval.json` is created and lists every file in `proto/` with its sha256, and `auto ux status checkout` reports the record as approved

### AC-13: Approve from the CLI in an interactive terminal
Given a user at an interactive terminal and a prototype for "checkout"
When the user runs `auto ux approve checkout`
Then the command exits 0 and `approval.json` is written with the sha256 of every prototype file

### AC-14: CLI approval refused without an interactive terminal
Given a prototype for "checkout" and a process whose stdin is not a terminal, such as an agent or a pipe
When that process runs `auto ux approve checkout`
Then the command exits non-zero, the output says approval needs an interactive terminal or the browser Approve button, and no `approval.json` is created or changed

### AC-15: A changed prototype invalidates approval
Given "checkout" has a valid `approval.json`
When any file in `proto/` is edited, added or removed
Then `auto ux status checkout` reports the approval as invalid because the prototype changed, and the stop gate treats "checkout" as not approved

### AC-16: Stop gate blocks a new screen with no approval
Given a project with a UI, `ux.gate` not set, and a change that adds a new screen file `app/checkout/page.tsx` with no valid approval covering it
When `auto verify stop` runs
Then the stop is blocked with a non-zero exit, the output names the new screen file and tells the user to create and approve a prototype first (`auto ux start`, `serve`, approve) or to waive it, and the block is counted in `auto harness metrics`

### AC-17: Stop gate passes with a valid approval
Given a change that adds a new screen file and a valid, unchanged approval covering it
When `auto verify stop` runs
Then the UX gate does not block and does not report a UX error

### AC-18: Framework-aware screen detection
Given changes that each add one new file: a Next.js `app/**/page.tsx` or `pages/*.tsx`, a React Router route module, a SvelteKit `src/routes/**/+page.svelte`, a Vue page or view, a Flutter screen, a SwiftUI screen view, an Android Compose screen, or any file in a directory named `screens`, `pages`, `views` or `routes`
When `auto verify stop` runs without an approval
Then each of these changes is treated as in scope and blocked

### AC-19: Components, tests and stories are not screens
Given a change that only adds new component files, test files such as `*.test.tsx` or `*.spec.ts`, or story files such as `*.stories.tsx`, including ones inside a `pages` or `screens` directory
When `auto verify stop` runs
Then the UX gate does not block

### AC-20: Modified existing screens are out of scope unless started
Given a change that only edits an existing screen file and no active `auto ux start` record exists
When `auto verify stop` runs
Then the UX gate does not block

### AC-21: Explicit start brings a change into scope
Given an active UX record "settings" started with `auto ux start settings --flow ...` that has no valid approval, and a change that only edits existing UI files
When `auto verify stop` runs
Then the stop is blocked with guidance to approve the "settings" prototype

### AC-22: Config screen globs override the defaults
Given `ux.screen_globs` in the config is set to `src/features/**/Screen.tsx`
When a change adds `src/features/cart/Screen.tsx`, and a separate change adds `src/pages/About.tsx`
Then the first change is blocked as a new screen and the second is not

### AC-23: Waive with a reason
Given a change that adds a new screen and has no approval
When the user runs `auto ux waive checkout --reason "internal admin screen, no UX review needed"` and then `auto verify stop`
Then the waive command exits 0, the stop gate does not block, the reason appears in `auto ux status checkout`, and `auto harness metrics` counts one more waiver

### AC-24: Waive without a reason is rejected
Given an in-scope change for UX record "checkout"
When the user runs `auto ux waive checkout` with no `--reason` or with an empty reason
Then the command exits non-zero, the output says a reason is required, and no waiver is recorded

### AC-25: Exemption comment in the new screen file
Given a new screen file that contains the comment `autopus:ux-exempt prototype skipped for spike`
When `auto verify stop` runs
Then the UX gate does not block and `auto harness metrics` counts the exemption as a waiver with that reason

### AC-26: Gate set to warn
Given `ux.gate: warn` and an in-scope change with no approval
When `auto verify stop` runs
Then the stop is not blocked, the output shows the same guidance as a warning, and the result is recorded in metrics

### AC-27: Gate set to off
Given `ux.gate: off` and an in-scope change with no approval
When `auto verify stop` runs
Then the UX gate shows no UX output and does not block

### AC-28: Projects without a UI are unaffected
Given a project with no UI, such as a CLI tool or library, and no `ux.gate` setting
When `auto verify stop` runs on any change
Then the UX gate shows no UX output and does not block

### AC-29: Gate works offline
Given the machine has no network access and no model is available
When `auto verify stop` runs on an in-scope change
Then the gate finishes with the same block or pass result as when the machine is online

### AC-30: Status overview
Given UX records exist that are in different states (references only, prototype with open notes, approved, approval invalidated, waived)
When the user runs `auto ux status`
Then the output lists each record with its id, its state, its reference count, its variant count and its open note count

### AC-31: Harness metrics
Given a session in which a prototype was created and revised twice, one record was approved, one was waived, and the gate blocked once
When the user runs `auto harness metrics`
Then the output shows UX counts for prototypes 1, revisions 2, approvals 1, waivers 1 and blocks 1
