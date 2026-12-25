# Design principles reach the agent, and screens show instead of explain (#502)

Acceptance criteria: `.autopus/specs/INTENT-show-dont-tell/`.

A user kept saying "too much text" and the text kept coming back. The principle was in `DESIGN.md`, but a file named in
`source_of_truth` replaced `DESIGN.md` in `auto design context`, so no agent ever read it.

| Decision | Why |
| --- | --- |
| `DESIGN.md` always comes first; the first readable `source_of_truth` file follows | The design file says what holds now; a reference is background. The file keeps at least half of the lines and leaves the reference what it does not need, so neither silences the other. Where `design.paths` names another design file, that file leads (the user chose it, and `auto init` writes a starter `DESIGN.md` everywhere) and `DESIGN.md` follows; its principles hold when the named file has none. |
| Sections whose heading says `principle` or `원칙`, with the sections under them, are outside `design.max_context_lines`, up to 200 lines | Principles are the part that must arrive. The cap keeps a file that calls everything a principle from flooding a review prompt. A document title that says "principles" does not mark the whole file. |
| Sections and files that did not fit are named under "Left out" | The reported file lost its end without a word. |
| The default principles are in the `DESIGN.md` template and, for a project without any, in `ux-first`; the project's own always win | A default nobody can change would be a rule, and products differ. |
| `glance` is a rubric key of its own | Folded into `hierarchy` it would not show in the score line. It also fails a screen that dropped what must stay (amount, recipients, consent). |
| `auto design text` compares captures of `body.innerText`; it warns from 1.5 times the text and 40 more characters, and fails only when nothing was compared | Counting source text would count hidden, translated and generated text wrongly. Growth can be right, so it is not a failure; a comparison of nothing is not a pass. |
| `lint.shared_components` names the wrapper and what it `replaces`, and only imports the change adds are judged | A library's exports cannot be told apart from a dialog by pattern. The reporter has about 80 old bypasses: recording them would add noise, and blocking them would stop the work. A file that already imported it, or was renamed, is not new. |
| The second user correction with one `--cause` on a UI path asks for a principle; the user decides | The records of `auto checklist` survive the session. `DESIGN.md` belongs to the user. |

Known limits: agents choose the `--cause` label, so two labels for one complaint are not joined. `innerText` misses
text drawn in a canvas, inside an iframe or a closed panel. The import check reads imports only: a component copied
into the project, an import in an `.mdx` file, a native `<dialog>` or a wrapper of the wrapped library is not seen.
