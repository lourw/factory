Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/store.go`: added `waitingNote(s, it)` next to `nextFor` — returns "" when no unmet requires, `blocked: requires <parked|dropped> <fid>` for the first parked/dropped requirement, else `waits on <fids> (starts automatically once they merge)`; `nextFor` now returns it at the top for ready items.
- `internal/factory/cmd_pm.go`: added `requiresLine(s, it)` returning `requires: 004 merged, 006 ready` (ids in `it.Requires` order, gray label via `st`, plain byte-for-byte on non-TTY); `showItem` prints it right after the `parked:` block when non-empty. Added `strconv` import.
- `internal/factory/requires_test.go`: added `TestWaitingNote` and `TestShowRequiresLine`; added `strings` import.
## Tests
- `TestWaitingNote` in `internal/factory/requires_test.go`: proves `nextFor` on a ready item with an unmet requirement says "waits on 001 (starts automatically once they merge)", switches to "blocked: requires parked/dropped 001" when the requirement is parked/dropped, and `waitingNote` is "" once it merges.
- `TestShowRequiresLine` in `internal/factory/requires_test.go`: proves `requiresLine` is "requires: 001 ready" for an item with a requirement and "" for one without.
## Follow-ups
- Run summary line (T2, out of scope here).
- `requiresLine` skips requirement ids that fail to parse or are missing from the items table (same tolerance as `unmetRequires`); no separate handling needed.
