## Goal
Add `cmdFmt` modelled on `cmdTest` and make `gateExcluded` skip `_fix` rows.
## Read first (only these; use the line ranges)
- `internal/factory/cmd_gate.go:128-131`: gateExcluded
- `internal/factory/cmd_gate.go:267-297`: cmdTest (copy its shape: GateCmd, ctxFor(worktreeTop()), runCheck, RecordGateRun, PASS/FAIL output, os.Exit(1))
- `internal/factory/main.go:164-167`: agent command registrations (add `"fmt": {cmdFmt, nil, "agent", "fmt: run format_fix in the current worktree"}`)
- `internal/factory/gate_cache_test.go:11-25`: temp git repo + gate row setup for a test
- `internal/factory/groom_test.go:44-53`: t.Chdir then call a cmd function in-process
- `internal/factory/ui_test.go:25`: captureStdout
## Do
- `gateExcluded`: add `|| strings.HasSuffix(name, "_fix")`.
- `cmdFmt(a Args)` in cmd_gate.go right after cmdTest: `GateCmd("format_fix")`; on error, `die("no format_fix configured (factory gate config format_fix '<cmd>')")`; run it like cmdTest without argument substitution; label `format_fix`.
- Register `fmt` in main.go's commands map next to `test`.
- Tests in a new `internal/factory/fmt_test.go`: `TestFmtRunsFormatFix` sets up a git repo as in gate_cache_test, inserts gate row `format_fix` = `touch fixed`, does t.Chdir(s.root), runs `captureStdout(t, func(){ cmdFmt(Args{}) })`, and asserts the file `fixed` exists and the output contains `PASS format_fix`. `TestGateExcludesFixRows` asserts gateExcluded("format_fix") is true and gateExcluded("format") is false.
## Verify
- `factory test internal/factory/fmt_test.go`, then `factory gate`.
## Constraints
- ~70 lines across cmd_gate.go, main.go and fmt_test.go. Don't change cmdTest or runGate.
