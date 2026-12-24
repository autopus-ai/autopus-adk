Update the UX-first step of the harness (`auto ux`, the ux-first skill, and the Stop gate in `auto verify stop`).

User's words (translated): "Claude Code and Codex now show images right in the chat, so the annotation and approval we had seems unnecessary. And whenever you do UX/UI design, always look up references on your own. The quality difference between doing it and not doing it is too big."

Decided:
1. Remove the browser annotation overlay, notes, and approval: `auto ux serve`, `auto ux notes`, `auto ux approve` and `auto ux start --choice` go away. The agent shows screenshots as images in the chat, and the person comments in the chat. Nothing waits for an approval.
2. References become the requirement. A screen needs at least 2 references to real product UI, each with a different URL and a different readable screenshot saved in .autopus/ux/<id>/refs/, plus what was observed, the pattern taken, why, and how it is adapted to the project's design system. Text-only references can be recorded but do not count. The bound of 8 references per record stays, but never prevents a screen from reaching its 2.
3. The Stop gate (`auto verify stop`, ux.gate block|warn|off, default block) blocks a new screen file, a largely rewritten existing screen file (at least 60 added lines that make up at least half of the file, ignoring whitespace-only changes), or a change to a screen named by a started record, when no record covers it with 2 references. Small edits to existing screens, components, tests and stories are not blocked. A waiver with a reason (`auto ux waive`) or an `autopus:ux-exempt <reason>` comment still lifts it.
4. The screenshot is checked when the reference is recorded, not at stop time, so a fresh clone (screenshots are not committed) is not blocked. Screens approved with an earlier version stay covered.
5. The agent does this without being asked: the always-on autonomy rule tells it to research references before writing UI code for any design work.
6. `auto harness metrics` counts researched records, waivers and blocks.
