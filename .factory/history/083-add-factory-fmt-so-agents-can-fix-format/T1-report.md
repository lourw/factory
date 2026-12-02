Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_gate.go`: `gateExcluded` now also returns true for names ending in `_fix`; added `cmdFmt` after `cmdTest` — runs the `format_fix` gate command via `GateCmd`/`runCheck` in `worktreeTop()`, records the run, prints `PASS format_fix (Ns)` or `FAIL format_fix ... log: <path>` + excerpt with exit 1, dies with `no format_fix configured (factory gate config format_fix '<cmd>')` when unset.
- `internal/factory/main.go`: registered `"fmt": {cmdFmt, nil, "agent", "fmt: run format_fix in the current worktree"}` next to `test`.
- `internal/factory/fmt_test.go`: new test file.
## Tests
- `TestFmtRunsFormatFix` in `internal/factory/fmt_test.go`: proves `factory fmt` runs the configured `format_fix` command in the current worktree and prints `PASS format_fix` (failed with build error before the change, passes after).
- `TestGateExcludesFixRows` in `internal/factory/fmt_test.go`: proves `gateExcluded("format_fix")` is true and `gateExcluded("format")` is false.
- `factory test internal/factory/fmt_test.go`: PASS. `factory gate --item 83 --task 1`: PASS (format, lint, test, build — no `_fix` rows run).
## Follow-ups
- None. cmdFmt takes the Args parameter for signature parity with other cmd functions but ignores it (no argument substitution per packet).
