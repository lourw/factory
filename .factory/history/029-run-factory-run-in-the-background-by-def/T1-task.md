## Goal
Pure decision logic plus a process spawner, both testable without a real run.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:130-164`: cmdRun flag handling, log dir creation and acquireRunLock
- `internal/tui/tui.go:13-17`: how the char-device check is done (copy only the Stat/ModeCharDevice part)

## Do
- New `internal/factory/detach.go`:
  - `func isTerminal(f *os.File) bool`: Stat, then `ModeCharDevice != 0`.
  - `func shouldDetach(foreground, dryRun, stdoutTerm bool) bool { return stdoutTerm && !foreground && !dryRun }`
  - `func spawnDetached(root, exe string, args []string) (int, error)`: open `/dev/null` (O_RDWR) for stdin/stdout; open `.factory/logs/run-detached.err` under root with O_CREATE|O_APPEND|O_WRONLY 0o644 for stderr. Build `exec.Command(exe, append(args, "--foreground")...)` with `Dir = root` and `SysProcAttr = &syscall.SysProcAttr{Setsid: true}`. Call `Start()`, then `go cmd.Wait()` so the child is reaped when it exits (a zombie would still pass `kill(pid, 0)` and keep the auto-attach alive forever); do not call `Release()`. Return the pid. Close the parent's copies of the files after Start.

## Verify
- Add `TestShouldDetach` in a new `internal/factory/detach_test.go`: a table over all 8 combinations; only (false, false, true) is true.
- Add `TestSpawnDetachedNewSession`: temp root with `.factory/logs`; `pid, err := spawnDetached(root, "/bin/sh", []string{"-c", "sleep 2", "x"})`. Assert no error, and `unix.Getsid(pid) == pid` (golang.org/x/sys/unix); then `syscall.Kill(pid, syscall.SIGKILL)`. sh ignores the trailing `--foreground`, since it lands in `$1`.
- `go test ./internal/factory/ -run 'TestShouldDetach|TestSpawnDetached'`

## Constraints
- ~60 lines across 2 files. golang.org/x/sys is allowed (already in go.sum).

## Out of scope
- Wiring into cmdRun (T2), the --foreground flag, README.
