## Goal
At the end of a run, you can see which items didn't start and why.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:1166-1220`: summary() — the `needs you` / `parked` blocks show the pattern; insert before the `counts` / `remaining:` block (`counts := map[string]int{}` is line 1200)
- `internal/factory/run.go:78-105`: newRunner — now `newRunner(s, slots)`, two args (--features merged into --slots) — and r.log (writes to stdout and, if set, r.logFile; logFile lines have styles stripped)
- `internal/factory/store.go:485-501`: waitingNote — added by T1, on this feature's branch; returns "" when the item isn't waiting, and for a ready item with unmet requires returns e.g. "waits on 001 (starts automatically once they merge)"

## Do
- In summary(), just before `counts := map[string]int{}`: loop `r.s.itemsWithStatus([]string{"ready"})`, keep items with non-empty `waitingNote(r.s, it)`. If any, `r.log("waiting (%d):", n)`, then for each `r.log("  %s %s: %s", fid(it.ID), it.Title, note)`. Leave the new lines unstyled (styling is out of scope).

## Verify
- Add `TestSummaryWaiting` in `internal/factory/requires_test.go` (add the `"os"` import): newTestStore; a := addItem "A" (backlog), b := addItem "B" set ready with requires = a's id. `r := newRunner(s, 1)` — two args now, see the newRunner call in TestActivateSkipsUnmetRequires. Open a temp file (`f, _ := os.CreateTemp(t.TempDir(), "log")`) and assign to `r.logFile`; call `r.summary()`; read the file with `os.ReadFile(f.Name())`. Assert it contains "waiting (1):" and "  002 B: waits on 001" (the note carries a parenthesized tail, so check a prefix substring), and that the "waiting" line appears before "remaining:".
- `go test ./internal/factory/ -run TestSummaryWaiting`, then `go test ./...` and `gofmt -l .` empty.

## Constraints
- ~25 lines across 2 files. No change to other summary lines; when nothing is waiting, print nothing new.

## Out of scope
- nextFor/show (T1). Styling.
