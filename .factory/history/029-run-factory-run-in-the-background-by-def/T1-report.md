Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/detach.go`: new file — `isTerminal` (Stat + ModeCharDevice check), `shouldDetach` (stdoutTerm && !foreground && !dryRun), `spawnDetached` (opens /dev/null O_RDWR for stdin/stdout, `.factory/logs/run-detached.err` under root with O_CREATE|O_APPEND|O_WRONLY 0o644 for stderr; `exec.Command(exe, append(args, "--foreground")...)` with Dir=root and SysProcAttr{Setsid: true}; Start, then `go cmd.Wait()` to reap, no Release; parent's file copies closed via defer after Start; returns pid).
- `internal/factory/detach_test.go`: new test file.
## Tests
- `TestShouldDetach` in `internal/factory/detach_test.go`: table over all 8 (foreground, dryRun, stdoutTerm) combinations; only (false, false, true) returns true.
- `TestSpawnDetachedNewSession` in `internal/factory/detach_test.go`: spawns `/bin/sh -c "sleep 2" x` in a temp root with `.factory/logs`; asserts no error and `unix.Getsid(pid) == pid` (child leads its own session), then SIGKILLs it.
- Focused: `factory test internal/factory/detach_test.go` — PASS (failed with build errors before the implementation existed).
## Follow-ups
- Out of scope per packet, not done: wiring into cmdRun, the --foreground flag itself, README (all T2).
- `spawnDetached` expects `.factory/logs` to exist (cmdRun already creates it before locking; the test creates it too). Creating the dir inside spawnDetached was not in the packet, so it was left out.
