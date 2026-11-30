Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/runstatus.go`: new file with `spinFrames` (braille frames, advanced every 250ms via `now.UnixMilli()/250%10`) and `runStatusLines(s, pid, now)`: header `factory run · pid N · B/S slots busy · up <elapsed>` from `run_slots`/`run_started` meta, then one line per running job (spinner frame, item tag, label, agent, elapsed) in item-id order, or `  idle` when none.
- `internal/factory/runstatus_test.go`: new test file.
## Tests
- `TestRunStatusLines` in `internal/factory/runstatus_test.go`: proves the idle case (header + `  idle`) and the running case (header contains `pid 42`, `1/3 slots busy`, `up 2m0…`; job line contains `[001 demo] build T1 · builder · `). Written first; failed on undefined `runStatusLines`, passes after implementation.
## Follow-ups
- None; wired to the packet exactly. `fmtElapsed` and `statusLines` in run.go untouched (reused, not redefined). Wiring into attach is T2 per the packet.
