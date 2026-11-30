Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `README.md`: added `## History in git` section after `## Git model` — contents of `.factory/history/` (`<NNN>-<slug>/` per item with spec/packets/reports/usage/events/`item.json`, `_project/` with code map, lessons, gate commands, shared config), written into each squash commit on `factory`, DB rebuild from it on `factory init` (existing items skipped), backfill via `factory internal history export [--all]` and manual `history import`, what stays local (DB, logs, cache, gate env, `worktree_root`/`cache_dir`), and the cross-clone item-id collision caveat.
- `internal/factory/main.go`: package doc no longer claims "Only code gets committed."; now states finished items and project setup are written as text to `.factory/history/` and committed with each squash merge.
- `internal/factory/docs_test.go` (new): `TestReadmeDocumentsHistory`.
## Tests
- `TestReadmeDocumentsHistory` in `internal/factory/docs_test.go`: asserts README contains `.factory/history`, `history export`, and `## History in git`; failed before the docs change, passes after (`factory test internal/factory/docs_test.go`).
- Full gate (`factory gate --item 23 --task 1`): PASS on all four checks.
## Follow-ups
- None.
