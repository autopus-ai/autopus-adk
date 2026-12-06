# Technical debt kept on purpose

`baseline.json` records the debt items this repository carries; the Stop hook and `auto debt check` refuse new
ones. Before the v0.52.0 release seven pull requests (#397–#403) removed what was a real copy of one concept:
1,166 items became 893 (repeated blocks 246 → 142, parallel implementations 722 → 587). What remains is listed
below by group with the reason it stays. Items not listed are small (repeated blocks under 20 lines, lists of
two or three shared values) and are left to the weekly `auto debt cleanup`, largest first.

Also not debt to remove: files near the size limit (`near-limit`) are under it and only warn, and lists or types
mirrored in another language (`mirror`) never block and are not recorded.

Same exported type names in different packages (`Candidate`, `ValidationError`, `Manifest`, `Finding`, `Rejection`,
`Adapter`, `Evidence`, `Decision`, `Outcome` …) name different concepts in each package; merging them would be wrong.

## roles/levels/statuses (refactor/debt-roles)
- pkg/config/quality_preset_history.go — past releases' presets recorded as they were; must not follow renamed constants.
- pkg/adapter/omp/omp_native_pipeline_route.go — the --effort allowlist inside generated TypeScript (includes ultra).
- pkg/cireport/findings.go, pkg/learn/types.go, pkg/qa/release/types.go, pkg/securityscan/finding.go — severity scales differ per domain and are JSON contracts; not effort.
- pkg/lore/validator.go — Lore Confidence trailer vocabulary.
- internal/cli/review_risk_tier.go, pkg/taskroute/validate.go — risk levels with different value sets.
- pkg/delivery/types.go, pkg/orchestra/orchestration_contract.go — delivery phase status and judge verdicts, other domains.
- pkg/qa/domainreadiness/types.go — scenario results (stale, rejected).
- pkg/qa/readiness/types.go — import-free QAMESH projection contract (SPEC-QAMESH-007).
- pkg/qa/record/types.go — recording dialect actions, not Playwright methods.
- pkg/qa/run/gui_policy_*.go, pkg/qa/scaffold/capture_producer_fixture.go — lists inside generated JS.
## file/dir/env/secret names (refactor/debt-names)
- skip-dir lists in internal/cli/canary_detect.go, internal/cli/check_rules_arch.go, pkg/design/path_policy.go, pkg/diskspace/reclaim_regen.go, pkg/freshness/manifest.go, pkg/qa/triage/locate.go, pkg/setup/scanner_tree.go, pkg/spec/context_collect.go — each walk skips a different set on purpose (build units, size gate, sensitive dirs, reclaimable dirs, manifest search, triage, tree summary, context).
- pkg/arch/analyzer_go.go — Go layer dirs, not module-root prefixes.
- pkg/techstack/policy.go, pkg/setup/validator.go — manifest sets for different judgements (greenfield; build files incl. Makefile).
- pkg/uxfirst/detect.go `uiDeps` (feat/ux-first) — UI renderers only, deciding whether a `.js`/`.ts` file under `routes/` or `pages/` is a screen; pkg/qa/project/signals.go also counts test runners and bundlers (playwright, vite) as web signals, and pkg/setup/scanner_detect.go names display frameworks including backends (express, nestjs). Merging either would make an Express router a screen or a UI project lose QA signals.
- pkg/qa/scaffold/stacks.go — intended dominant-stack order.
- pkg/freshness/manifest.go toolVersionNames — asdf/mise plugin aliases.
- pkg/qa/testscenario/types.go, pkg/verifygate/plan.go — allowed runners and package managers, not languages.
- pkg/detect/detect.go — tools to install.
- internal/cli/eval_harness_export.go vs pkg/e2e/env.go — signer child env allowlist vs keys resolved with go env.
- secret word lists in 8 places (doctor projection, output JSON, model display, bearer with space, authorization colon, token prefixes, env allowlist, QA safety) — each guards a different surface; merging changes what is masked.
- internal/cli/spec_review_fingerprint_git.go vs internal/cli/status_hygiene_families.go — two review artifact sets with different members.
## platform/model/tool names (refactor/debt-platform)
- scripts/benchmarks/harness/surface_driver/main.go — built alone inside past revision trees (v0.50.122 …); may use only the API those had.
- pkg/workflow/schema_validate.go — closed security whitelist of model slugs against JS injection; keeps past slugs, must not follow canonical models.
- Ordered or partial platform lists (UI column order, binary search order, --platform range, read-only projections, supported review/feedback targets) are built from the detect constants and stay their own subsets.
- pkg/config/migrate_retired_commands.go — providers a past release shipped; frozen.
## repeated code blocks (refactor/debt-dups)
- pkg/adapter/codex/codex_config_structural_validate.go vs pkg/reamcp/codex_validate.go — a deliberate TOML validator mirror kept equal by TestReaCodexValidatorMatchesMerge.
- pkg/adapter/{antigravity,claude,codex,opencode}.go one-line interface methods — removing them needs an embedded base struct that breaks &Adapter{} literals.
- opencode_specs.go prompt paths vs antigravity_lifecycle.go — different subsets.
- scripts/ute_*.sh — the block's member list is hashed into admission/freeze manifests.
- pkg/worker/knowledge/excluder.go vs pkg/e2e/env.go — gitignore parser vs env parser.
## round 2: adapter/content duplicates (refactor/debt-dups2)
- pkg/adapter/codex/codex_config_structural_validate.go vs pkg/reamcp/codex_validate.go (7) — intended TOML validator mirror.
- one-line interface methods in antigravity/claude/codex/opencode adapters (2).
- pkg/adapter/omp/omp_model_doctor_receipt.go vs omp_model_receipt.go — the legacy receipt is a frozen copy for decoding the old schema.
- omp_model_receipt.go and omp_model_integration_ownership.go *Body types — the digest-signing schema (the receipt minus its digest field); its JSON bytes are the digest input.
## round 2: other duplicates (refactor/debt-rest2)
- internal/companionmanifest/receiptverify, scripts/companion-release/manifestverify, pkg/companionmanifest — standard-library-only verifiers built apart from the producer; importing it would end the independence.
- pkg/evalregression/report.go vs pkg/harneval/report_v1.go — consumer mirror and producer (REQ-ECI-SEAM-001); ProducedAt types differ.
- pkg/memindex/hash.go vs pkg/qa/run/planner_helpers.go — unrelated packages, no common owner for 15 lines.
- pkg/orchestra/provider_validation.go vs pkg/pipeline/team_pane.go — pipeline does not import orchestra; 10 lines.
- pkg/qa/journey/desktop_observation_policy.go — two grammars documented as free to diverge.
- pkg/qa/scenario vs pkg/qa/testscenario ValidationError — callers tell them apart with errors.As.
- scripts/ute_*.sh — hashed evidence chain; members must stay inline.
## round 2: same-shape types and bench lists (refactor/debt-types2)
- standalone verifiers and oracles that redeclare signed schemas on purpose: cmd/harneval-oracle, internal/companionmanifest/receiptverify, scripts/companion-release/manifestverify, scripts/companion-release/execsmoke.
- strict input schemas kept apart from report types: internal/cli/pipeline_omp_context_observation_types.go; sanitized operator output: internal/cli/platform_omp_projection_types.go.
- kernel ABI structs declared where the syscall is made (proc_regionwithpathinfo).
- wire types of a different protocol or field set: qa/run desktop_observe_v2 vs desktopobserve (v1), qa/report views vs capture/evidence, domainreadiness projection, record jsonl mirror, worker host vs sidecar, a2a vs mcpserver JSON-RPC ids, connect vs worker/setup device code, loop workspace vs multi, orchestra vs worker usage decoders.
- CLI option and output types whose tags or fields differ from the pkg runtime types; pkg/evalregression vs pkg/harneval (ProducedAt).
- bench scripts: arm description table, Go arm order printed in output, per-sandbox records and env allowlists, closed signal tables, scripts that share no import (grade_c/report_c, codex_observe_c), the pilot's literal codex argv.
## raw writes and vacuous tests recorded when the lint arrived (feat/review-lessons-lint)
- 2 `safe-write-helper` items: pkg/harnessfb/fs.go and pkg/checklist/fs.go declare themselves the safe write helpers (os.Root, no symlinks, kept file modes); their writes are exempt by that declaration.
- 498 `unsafe-write` items: raw os/fs writes written before the helpers were declared (8 of them arrived with #414: the scratch copies of the mutation and hostile-environment runs). Most write the harness's own runtime state, temporary directories and test fixtures for the QA tools, or the benchmark scripts; moving them behind the helper is cleanup work, item by item, not a reason to block every session now. A new raw write blocks.
- 115 `vacuous-test` items: tests that assert nothing (62, mostly CLI smoke tests that only run a command) or only "none / zero / no error" about a function no test or helper of their package shows returning something (53; an `if err != nil { t.Fatal }` guard counts as a no-error check). Each needs a positive control, a real assertion, or `autopus:allow vacuous-test <reason>`; a new one blocks.
