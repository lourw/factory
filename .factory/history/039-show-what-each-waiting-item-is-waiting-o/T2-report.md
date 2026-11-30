Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: in summary(), before the `counts`/`remaining:` block, collect ready items with non-empty `waitingNote(r.s, it)`; if any, print `waiting (N):` then one unstyled `  NNN <title>: <note>` line per item. Nothing printed when no ready item is waiting.
- `internal/factory/requires_test.go`: added `TestSummaryWaiting` and the `"os"` import.
## Tests
- `TestSummaryWaiting` in `internal/factory/requires_test.go`: ready item B requiring backlog item A; runs `r.summary()` with `r.logFile` on a temp file and asserts the log contains "waiting (1):" and "  002 B: waits on 001", and that the waiting line precedes "remaining:". Failed before the change, passes after.
## Follow-ups
- Packet said `newRunner(s, 1)` is two args; HEAD is `newRunner(s, slots, features)` (three), so the test uses `newRunner(s, 1, 1)` per the existing TestActivateSkipsUnmetRequires call.
- `factory test TestSummaryWaiting` (bare pattern) reported PASS vacuously without the implementation; verification was done with `factory test internal/factory/requires_test.go`, which failed then passed as expected.
