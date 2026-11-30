Verdict: PASS

## AC check
- AC1: ✅ README.md:112-119 has `## History in git` in the required spot (after `## Git model`, before `## Priorities and bugs`), covering contents (`<NNN>-<slug>/` item dirs + `_project/`), squash-commit inclusion, `factory init` rebuild with skip-existing, `history export [--all]`/`import` backfill, local-only items, and the id-collision caveat. Cross-checked against code: run.go:1415,1448 (stageHistory into squash commit), cmd_pm.go:100 (init → initImportHistory), history.go:17 (skip existing ids), main.go:171 (usage string), history_project.go:14 (worktree_root/cache_dir excluded).
- AC2: ✅ main.go:4-5 replaces "Only code gets committed." with the exact requested wording, rest of comment kept. docs_test.go:15 asserts README contains `.factory/history` (plus `history export` and `## History in git`); reads the real file via os.ReadFile("../../README.md"), so it fails if the section is removed — not tautological.

## Test runs
- `factory test docs_test.go`: PASS
- `factory gate --item 23 --task 1`: PASS (format, lint, test, build)

## Findings
- [nit] README.md:114: "reports, usage" are doc-kind .md files written by history.go:226-233; events live inside item.json rather than as a separate file. Phrasing is accurate enough ("spec, task packets, reports, usage, events, `item.json`") but a reader could expect a standalone events file. No change required.

Scope: 3 files, ~31 lines, docs/test only, no behavior changes, no per-item size figure quoted. No leftover debug code.
