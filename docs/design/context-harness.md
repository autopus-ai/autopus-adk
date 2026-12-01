# Design: project context the harness discovers and proves

Status: proposed 2026-12-01. No code yet; this note decides what to build first.

## Problem

The harness ships the same rules to every project. What an agent needs to avoid mistakes in *this*
project — which tests skip silently, which suite cannot fit the Stop budget, which mock pins SQL text —
is learned one incident at a time and kept in one agent's private memory, where Codex, another session
or a person never sees it.

What `/auto setup` writes today describes the stack (`.autopus/project/tech.md`, `structure.md`) and
checks nothing. In this repository `tech.md` says `make test` is `go test -race ./...`; the Makefile
runs it with `-tags integration` and moves the process-heavy tests to a separate `-p 1` run, and the
linter that gates a merge is CI's golangci-lint, not the `go vet` of `make lint`. Those are the two
facts an agent verifying a change needs, and the generated description gets both wrong without anyone
noticing, because nothing reads it to decide anything.

## Measurement

One maintainer's agent memory for a three-repository workspace (an ADK, a backend, a desktop app):
98 facts written down over about two months, each because its absence had cost time. Each was
classified by scope and, for repository facts, by the cheapest way a harness could have found it.

| Scope | Facts | Where it belongs |
| --- | ---: | --- |
| Repository (true for anyone with the repo) | 42 | shared with every agent and person on the repo |
| External tool or platform behaviour (bash 3.2, macOS, a CLI's print mode) | 18 | shipped with ADK, generic |
| User or product decisions | 13 | already rules or specs |
| Machine or infrastructure (this Mac, a runner, a hosting binding) | 16 | local to the machine, never committed |
| How the agent should work | 9 | already harness rules |

The 42 repository facts, by how they could have been found:

| Source | Facts | Examples (generalised) |
| --- | ---: | --- |
| Static read of the repo and its CI | 9 | CI runs build-tagged and live tests the local suite skips; unit mocks match SQL text literally; generated templates have golden tests; artifact retention caps; the secret-scan ignore list breaks under squash |
| One observed run | 10 | integration tests print `ok` while every test skipped (missing container socket); a package that takes 4x the Stop budget; a size gate that counts doc comments; an installed binary older than the repo's config |
| CI and git history | 6 | a flaky family on one runner; failures on unrelated branches from a fixed temp name; a driver type that fails only in integration |
| Only a person's account of an incident | 17 | release-pipeline ordering, daemon recovery rules |

19 of 42 (45%) were discoverable on day one without any incident, 25 (60%) with history mining. The
other 40% can only be written by someone who lived through the incident; the harness's job there is
to give them a shared home and keep them true, not to find them.

## Decisions

| Decision | Why |
| --- | --- |
| A context fact is a claim that changes what an agent does, with a source and either a check or dated evidence; not a description | A description is wrong silently (`tech.md`'s test and lint commands); a fact with a check fails loudly when it stops being true |
| Facts live in the repository, one per file under `.autopus/context/`, with a one-line index loaded by the rules | Private agent memory is invisible to other agents and people; one file per fact keeps review and removal cheap (the memory format already works) |
| Build discovery in measured order: static read and one observed run first, history mining second | 19 of 42 facts, with no model call needed for most; history adds 6 |
| Static read compares what CI runs with what the local verification runs: build tags, services, env, timeouts, merge method, coupled goldens | Most static facts were exactly that gap; `auto ci report` and `auto verify plan` already parse both sides |
| One observed run records per-package time against the Stop budget, tests reported `ok` with all subtests skipped, and env variables that change results | These are the run facts above; each is mechanical to detect |
| A discovered fact is proposed, not committed: a person approves it, or a check independent of how it was found proves it | A wrong shared fact misleads every agent on the repo. A check that re-runs the proposing detector on the same tree always passes (in review it admitted 12 proposals, wrong ones included), so scan facts need a person and their `scan:` check only reports staleness; a probe fact enters when a separate probe run observes it again; a committed `cmd:` check runs only with `--allow-cmd` |
| Staleness is a ratchet: a fact whose check fails or whose evidence is older than its window is reported by `auto doctor` and the weekly cleanup | Same mechanism as `auto debt`; facts must be removed as readily as added |
| Machine facts go to a git-ignored local file; external tool facts become an ADK knowledge pack | 34 of 98 facts are not about the repository; committing them would leak one machine's layout into every clone |
| Only the index is loaded each session; a fact's body is read when its paths or commands match | In Pilot C the extra verification steps cost 4-5x and only the review produced measured value, so context must not cost tokens when irrelevant |

## A fact is debt: the ladder

Other harnesses stop at two places: generated descriptions (Kiro steering, Claude Code `/init`, Devin
repository knowledge) and memories learned from conversation that stay private and unverified (Claude
Code auto memory, Cursor and Windsurf memories; Windsurf's own docs advise against relying on them for
durable knowledge). The closest to preventing mistakes is environment as code (Copilot's
`copilot-setup-steps.yml`, Devin's repository setup): the agent starts in a working environment instead
of being told about a broken one.

A fact an agent must know means the project or a tool still carries a trap. Each fact moves to the
highest rung it can reach, and the metric is facts retired by moving up, not facts stored:

1. **Eliminate**: fix the environment, script or tool so the trap is gone (a setup step provisions the
   container socket; the rule text and the size gate agree).
2. **Enforce**: a check, hook or test refuses the mistake (`auto doctor` flags a review model that
   differs from the preset).
3. **Inform**: a shared fact in `.autopus/context/` with evidence and a staleness check.
4. **Remember**: private agent memory, the rung everything starts on today.

The incident facts (40% of the measurement) are captured where the cost was paid: an agent writing a
memory, a Stop-hook block, a CI failure. The next increment harvests repository-scoped facts from those
signals (Claude Code auto memory first) into proposals labelled with the highest rung they can reach.

## Rejected

- **A model summarises the repository into documents at setup** (today's `tech.md`): it misses the
  facts that matter (test tags, the gating linter) and enforces nothing.
- **Committing facts the model discovered without a check or an approval**: one wrong fact misleads
  every agent on the repository.
- **Running discovery every session**: cost; it runs at setup, when CI or build files change, and after
  an incident.
- **Keeping repository context in agent memory**: the current state, measured above; it is per agent and
  per machine.

## First increment and its acceptance

`auto context scan` (static read) and `auto context probe` (one observed run) propose facts into
`.autopus/context/`. Acceptance: on the three workspace repositories they rediscover at least 12 of the
19 static and run facts above, propose no machine-specific fact as a repository fact, and add nothing to
a session's context beyond the index when no fact matches.
