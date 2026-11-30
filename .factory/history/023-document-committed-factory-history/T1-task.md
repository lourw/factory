## Goal
Accurate docs for committed history: a README section plus a corrected package doc, guarded by a test.

## Read first (only these; use the line ranges)
- `README.md:106-111` (`## Git model`; the new section goes right after it, before `## Priorities and bugs`)
- `internal/factory/main.go:1-7` (package doc; line 4 wrongly says "Only code gets committed.")
- `internal/factory/main.go:170` (the `history` command usage: `factory internal history export [--all] | import`)
- `internal/factory/history_project.go:10-21` (config keys `worktree_root`, `cache_dir` are excluded as machine-local)
- `internal/factory/factory_test.go:36-57` (`TestInitInstructionsSingleSourced`: how tests read repo files)

## Do
- README: add `## History in git` (~12–18 lines) after the Git model section, covering:
  - contents of `.factory/history/`: one `<NNN>-<slug>/` dir per finished item (spec, task packets, reports, usage, events, `item.json`) and `_project/` (code map, lessons, gate commands, shared config);
  - written into each squash commit on `factory` when an item merges, so it lands on main with the code;
  - a fresh clone rebuilds the DB from it on `factory init` (items already in the DB are skipped);
  - backfill existing items with `factory internal history export [--all]`, then commit; `factory internal history import` loads it manually;
  - stays local: `.factory/factory.db`, logs, cache, gate env, machine paths (`worktree_root`, `cache_dir`);
  - caveat: item ids can collide if two clones create items independently.
- `internal/factory/main.go` package doc: replace "Only code gets committed." with: "Finished items and project setup are also written as text to .factory/history/ and committed with each squash merge." Keep the rest of the comment.
- Add `TestReadmeDocumentsHistory` in a new `internal/factory/docs_test.go` (package `factory`): `os.ReadFile("../../README.md")`, assert it contains `.factory/history`, `history export`, and `## History in git`; `t.Fatal`/`t.Errorf` on each miss.

## Verify
- `go test ./internal/factory -run TestReadmeDocumentsHistory`, then `gofmt -l .` empty and the full gate.

## Constraints
- ~35 changed lines across 3 files. No behavior changes.
- Don't quote a per-item size figure.

## Out of scope
- Skill, template, or code changes beyond the doc comment.
