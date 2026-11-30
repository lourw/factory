Verdict: PASS

## AC check
- AC1: ✅ TestShouldDetach (detach_test.go:12) covers all 8 combinations; only (fg=false, dry=false, term=true) expects true. Non-tautological: inverting the expression in detach.go:20 fails the table.
- AC2: ⚠️ weak test — session leadership is proven (TestSpawnDetachedNewSession: unix.Getsid(pid)==pid; fails if Setsid is dropped), and spawn succeeds. But the `--foreground` append (detach.go:38) and the /dev/null stdin/stdout + run-detached.err stderr redirections (detach.go:27-42) are correct by inspection yet unasserted: removing the append or swapping ef for os.Stderr keeps the test green. Packet prescribed exactly this test, so not blocking.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/detach_test.go:33`: test asserts only sid==pid. Scenario: drop `append(args, "--foreground")` or set cmd.Stderr=os.Stderr → test still passes despite AC2. Strengthen: have the child write stderr and its /proc/self/cmdline into the temp root, then assert the err file content and the trailing --foreground.
- [nit] `internal/factory/detach.go:38`: `append(args, "--foreground")` mutates the caller's backing array when cap(args)>len(args). Scenario (T2): caller reuses a spare-capacity arg slice after spawn and sees a corrupted element. Fix: `args = append(append([]string{}, args...), "--foreground")`.
- [nit] Packet budget said ~60 lines across 2 files; actual is 102 (51+51). Prescribed table+test content accounts for it; no scope creep (commit touches only the 2 files).

## Evidence
- factory test internal/factory/detach_test.go → PASS; factory gate --item 29 --task 1 → PASS (format, lint, test, build).
- Diff matches worktree files exactly; isTerminal mirrors internal/tui/tui.go:14-15 Stat/ModeCharDevice pattern; golang.org/x/sys v0.49.0 is a direct dep in go.mod:6.
- /proc live-child inspection attempted but pgrep/go raw commands are permission-blocked in this verifier session; gate's full test run covers execution.
