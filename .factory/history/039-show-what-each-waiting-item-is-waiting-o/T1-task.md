## Goal
Board and show explain why a ready item hasn't started.

## Read first (only these; use the line ranges)
- `internal/factory/store.go:477-503`: next, nextFor (nextFor already special-cases backlog at the top)
- `internal/factory/store.go:324-339`: unmetRequires (ids not merged, ascending)
- `internal/factory/run.go:108-115`: fids ("004, 006")
- `internal/factory/cmd_pm.go:131-150`: the start of showItem (status/parked/worktree/agents/next lines)
- `internal/factory/requires_test.go:1-60`: existing tests to copy the setup style from

## Do
- Add `func waitingNote(s *Store, it Item) string` in store.go near nextFor: `u := s.unmetRequires(it)`; return "" if empty. Walk u; for the first id whose item status is `parked` or `dropped` (query `SELECT status FROM items WHERE id=?`), return `fmt.Sprintf("blocked: requires %s %s", status, fid(id))`. Otherwise return `"waits on " + fids(u) + " (starts automatically once they merge)"`.
- nextFor: at the top, `if it.Status == "ready" { if w := waitingNote(s, it); w != "" { return w } }`.
- Add `func requiresLine(s *Store, it Item) string` in cmd_pm.go: return "" if `it.Requires == ""`; otherwise `"requires: "` + entries `fid(id)+" "+status` (status from the items table, ids in it.Requires order) joined with ", ". E.g. `requires: 004 merged, 006 ready`.
- showItem: right after the `parked:` block (line ~141), if `l := requiresLine(s, it); l != ""`, print it. On a TTY you may style the `requires:` label with `st(tui.Gray, ...)` like the other labels, but the plain output must be exactly `requires: 004 merged, 006 ready`. Simplest: build the value without the prefix in a helper and print `st(tui.Gray, "requires:") + " " + value`; test the plain string.

## Verify
- Add `TestWaitingNote` in `internal/factory/requires_test.go`: items a, b; set both ready; b requires a (UPDATE items SET requires). Reload b. `nextFor(s, b)` == "waits on 001 (starts automatically once they merge)". UPDATE a to parked: nextFor starts with "blocked: requires parked 001". UPDATE a to dropped: "blocked: requires dropped 001". UPDATE a to merged: `waitingNote(s, b)` == "".
- Add `TestShowRequiresLine`: same setup with a ready; `requiresLine(s, b)` == "requires: 001 ready"; `requiresLine(s, a)` == "".
- `go test ./internal/factory/ -run 'TestWaitingNote|TestShowRequires'` then `go test ./...` and `gofmt -l .` empty.

## Constraints
- ~50 lines across 3 files. Plain output of every other line unchanged; items without requires print no new line.
- Stdlib only.

## Out of scope
- The run summary (T2). Styled board rendering. Changing unmetRequires or fids.
