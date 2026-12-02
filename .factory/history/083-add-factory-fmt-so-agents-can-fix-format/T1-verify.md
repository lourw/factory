Verdict: PASS

## AC check
- AC1: ✅ TestFmtRunsFormatFix (fmt_test.go:11) runs cmdFmt against a real store with gate row format_fix=`touch fixed`, asserts the `fixed` file exists (command actually ran in the worktree) and output contains `PASS format_fix`. Code (cmd_gate.go:300-317) mirrors cmdTest verbatim: FAIL branch prints `FAIL format_fix (Ns) log: <path>` + excerpt and os.Exit(1); unset GateCmd dies with the exact packet string `no format_fix configured (factory gate config format_fix '<cmd>')` (GateCmd returns sql.ErrNoRows when no row, store/gate.go:29). `fmt` registered in main.go commands map next to `test`.
- AC2: ✅ TestGateExcludesFixRows asserts gateExcluded("format_fix")=true and gateExcluded("format")=false; would fail if the HasSuffix("_fix") clause (cmd_gate.go:129) were removed. gateExcluded is the filter runGate uses (cmd_gate.go:143), so format_fix is skipped by `factory gate`.

Ran: `factory test internal/factory/fmt_test.go` → PASS (test_focused = `go test ./$(dirname {})`, so the package incl. fmt_test.go ran). `factory gate --item 83 --task 1` → GATE: PASS (format, lint, test, build).

Constraints honored: diff is ~43 lines across the three named files (≤~70); cmdTest and runGate untouched; test setup follows the gate_cache_test git-repo pattern and the established t.Chdir/findRoot idiom (groom_test.go:52).

## Findings
- [nit] `internal/factory/fmt_test.go`: only the PASS path is tested; the FAIL path (exit 1, log path + excerpt) and the unset-config die have no regression test. Packet explicitly scoped tests to these two cases, and both branches are verbatim copies of cmdTest's proven structure, so non-blocking.

Notes (not findings): this repo has no format_fix row configured, so live `factory fmt` here dies with the not-configured message as specced; the installed `factory` binary predates the commit, so behavior was verified via go tests, not the live CLI. `factory gate format_fix` is skipped like setup/_focused rows — pre-existing gateExcluded semantics, unchanged by this diff.
