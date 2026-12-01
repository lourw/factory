## Goal
Move `parseRequires` and `unmetRequires` out of internal/factory/store.go into internal/store as `ParseRequires`/`UnmetRequires`, with factory wrappers of identical signature so no caller changes. This finishes shrinking store.go's raw row access (spec: the requires helpers move with the bookkeeping).

## Read first (only these; use the line ranges)
- `internal/factory/store.go:287-336`: the two functions verbatim — `parseRequires(s *Store, selfID int, v string) (string, error)` and `(*Store).unmetRequires(it Item) []int`.
- `internal/factory/store.go:338-358`: the delegation-wrapper pattern to copy (`itemErr` → `s.Store.Item`).
- `internal/factory/requires_test.go:10-40`: existing tests that must keep passing unchanged.
- Callers (do not change): `cmd_import.go:123`, `cmd_human.go:445`, `runner.go:160,190,265`, `store.go` `waitingNote`/`refreshItemStatusErr` use `unmetRequires`.

## Do
- Add to `internal/store/store.go` (after `Event`, before the task section): `func (s *Store) ParseRequires(selfID int, v string) (string, error)` and `func (s *Store) UnmetRequires(it Item) []int` — bodies moved verbatim (the `s.db.QueryRow` calls are legal in package store; keep the SQL and error strings byte-identical: `bad required item id %q`, `item %d cannot require itself`, `no item %d`).
- In `internal/factory/store.go` replace both function bodies with one-line delegations, keeping the exported doc comments' first lines on the wrappers:
  - `func parseRequires(s *Store, selfID int, v string) (string, error) { return s.Store.ParseRequires(selfID, v) }`
  - `func (s *Store) unmetRequires(it Item) []int { return s.Store.UnmetRequires(it) }`
- Do not change `waitingNote` (its `s.db` read is allowed in store.go).

## Verify
- `internal/factory/requires_test.go` must pass unchanged (`factory test internal/factory/requires_test.go`): it covers dedupe/sort, self-id rejection, unknown-id rejection and unmet ordering.
- Add one test `TestParseRequiresStoreMethod` in `requires_test.go`: call `s.Store.ParseRequires(0, " 3,1,1 ")` directly and assert `"1,3"` plus `err == nil`, proving the new export.
- Full gate after.

## Constraints
- Expected size: ~90 changed lines (pure moves) across 2 files + test. Much bigger → stop and report.
- Error message strings are parsed by agent return handling — byte-identical.
- Don't touch: scheduler.go, cmd_import.go, cmd_human.go, waitingNote, schema.

## Out of scope
- Making `unmetRequires`/`waitingNote` return errors (callers treat them as infallible). Any cmd_must.go changes.
