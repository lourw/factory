Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_gate.go`: cmdTest now reads `--run` via `a.flag("run")`; dies with `test_focused has no {run} placeholder (factory gate config test_focused '... {run}')` when `--run` is given but the command has no placeholder; otherwise replaces every `{run}` with the shell-quoted name (`''` when absent) before the existing `{}` substitution.
- `internal/factory/main.go`: updated `test` usage string to `test <file...> [--run name]: run test_focused in the current worktree ({run} gets the name)`.
- `internal/factory/test_cmd_test.go` (new): in-process cmdTest tests copied from fmt_test.go pattern (temp git repo, gate row, t.Chdir, captureStdout).
## Tests
- `TestCmdTestRunPlaceholder` in `internal/factory/test_cmd_test.go`: `--run TestX` on `echo {} {run} > out` writes `a_test.go TestX` — proves AC1 substitution.
- `TestCmdTestRunDefaultEmpty` in `internal/factory/test_cmd_test.go`: without `--run`, `{run}` becomes `''` (out content `a_test.go \n`) — proves AC1 default/unchanged whole-file behaviour.
- `TestCmdTestRunWithoutPlaceholderDies` in `internal/factory/test_cmd_test.go`: `--run X` against `echo {}` panics with dieError containing `no {run} placeholder` — proves AC2.
- All three failed before the change and pass after; `factory test internal/factory/test_cmd_test.go` PASS, `factory gate --item 84 --task 1` PASS.
## Follow-ups
- New placeholder uses local var `rq` instead of the packet's `q` because `q` is already the quoted-positional slice in cmdTest; behaviour identical.
- One intermediate focused-test run showed unrelated scheduler-test noise ("sql: database is closed") in the same package; clean runs before and after the change, and the gate's full test run, pass — pre-existing flakiness, not caused by this change.
