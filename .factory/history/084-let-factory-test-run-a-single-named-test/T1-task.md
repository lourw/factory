## Goal
Teach cmdTest about `--run`.
## Read first (only these; use the line ranges)
- `internal/factory/cmd_gate.go:267-297`: cmdTest (find it by name if lines shifted after item 083)
- `internal/factory/main.go:49-80`, `internal/factory/main.go:117`: parseArgs (non-bool `--run X` / `--run=X` land in a.Flags) and a.flag
- `internal/factory/fmt_test.go` (added by item 083): in-process command test with a temp git repo, gate row, t.Chdir and captureStdout; copy it
## Do
- In cmdTest, after reading `cmd`: `run, hasRun := a.flag("run")`. If hasRun and `!strings.Contains(cmd, "{run}")`, call `die("test_focused has no {run} placeholder (factory gate config test_focused '... {run}')")`. Then `q := "''"; if hasRun { q = shellQuote(run) }` and `cmd = strings.ReplaceAll(cmd, "{run}", q)` before the existing `{}` substitution.
- Update the `test` usage string in main.go's commands map: `test <file...> [--run name]: run test_focused in the current worktree ({run} gets the name)`.
- Tests in new `internal/factory/test_cmd_test.go`. Set test_focused to `echo {} {run} > out`. Assert that `cmdTest` with Pos `a_test.go` and Flags run=`TestX` writes `a_test.go TestX`. Assert that without `--run` it writes `a_test.go` plus the empty-quoted run (out content `a_test.go \n` after trimming). Assert that with test_focused `echo {}`, `--run X` dies: recover the dieError panic with `defer func(){ r := recover(); ... }()` and check the message contains `no {run} placeholder`.
## Verify
- `factory test internal/factory/test_cmd_test.go`, then `factory gate`.
## Constraints
- ~60 lines: cmd_gate.go, main.go and one new test file. Don't change how `{}` is substituted.
