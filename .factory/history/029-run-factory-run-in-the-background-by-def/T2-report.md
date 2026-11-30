Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: cmdRun now calls `detachRun(s)` and returns when `shouldDetach(a.Bools["foreground"], false, isTerminal(os.Stdout))`, right after the dry-run branch and before the logs/jobs MkdirAll — non-TTY stdout is untouched (AC3).
- `internal/factory/detach.go`: added `detachRun(s *Store)` — dies with `a factory run is already active (pid %d); factory attach to follow` if a run is active; spawns the detached `--foreground` child (stderr → run-detached.err); polls 100ms×100 until `activeRunLog` reports the child pid with a non-empty log, printing the last 20 lines of run-detached.err and exiting 1 if the child dies first (or never takes the lock in 10s); prints the started/log-path line and the Ctrl-C/attach/stop hint; SIGINT (caught via signal.Notify in a goroutine) prints `detached; run continues (pid N)` and exits 0; then `followLog(log, os.Stdout, activeRunLog pid == pid, 250ms)`.
- `internal/factory/main.go`: run command bools now `{"dry-run", "foreground"}`; usage mentions `[--foreground]` and "(on a terminal it runs in the background and attaches; --foreground blocks)".
- `README.md`: command table run row, a new "Background by default" bullet in How a run works, the Ctrl-C bullet (detach vs foreground-stop semantics), and the Stuck run bullet (factory stop / --kill) updated.
## Tests
- `TestRunUsageMentionsForeground` in `internal/factory/detach_test.go`: run usage contains `--foreground` and bools contain `foreground`; failed before the change, passes after.
- `TestShouldDetach` and `TestSpawnDetachedNewSession` (T1) still pass; full `go test ./...` (includes the e2e suite, which invokes `factory run` with stdout redirected → shouldDetach false) passes unchanged via the gate.
## Follow-ups
- Packet didn't dictate behavior for the 10s poll timing out while the child is still alive (lock taken but no log path, e.g. racing foreign lock): detachRun prints the run-detached.err tail and exits 1 rather than hanging.
- The README command-table row also gained `--foreground` (packet named only the three prose spots); keeping the table truthful seemed in-spirit.
- `signal.Stop` is not called after followLog returns; process exits immediately after, so it is moot.
