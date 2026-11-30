## Goal
Wire the helpers into `factory run`: start in the background, wait for it to take the lock, follow its log, and let Ctrl-C detach.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:129-166`: cmdRun up to acquireRunLock. Detach after the dry-run branch (`run.go:154-157`), before the log file is created — i.e. before the `check(os.MkdirAll(...logs/jobs...))` line at `run.go:158`, which is also before the tui.Live setup right after acquireRunLock (`run.go:166-170`).
- `internal/factory/run.go:708` (`lastLines(s string, n int)`)
- `internal/factory/detach.go:10-51` (`isTerminal`, `shouldDetach`, `spawnDetached`): from T1. Note `spawnDetached` appends `--foreground` itself and sends the child's stderr to run-detached.err.
- `internal/factory/attach.go:57-80` (`followLog`): from item 028
- `internal/factory/git.go:230-252` (`activeRun`, `activeRunLog`): from item 026; `git.go:255-258` (`acquireRunLock`) holds the existing already-active message
- `internal/factory/main.go:141`: the run command entry (bools and usage; now `[]string{"dry-run"}` and `run [--slots 2] ...`)

## Do
- In cmdRun, after the dry-run branch (`run.go:154-157`) and before the `check(os.MkdirAll(filepath.Join(s.root, ".factory", "logs", "jobs"), 0o755))` line (`run.go:158`): if `shouldDetach(a.Bools["foreground"], false, isTerminal(os.Stdout))`, call `detachRun(s)` and return.
- `detachRun(s *Store)` in detach.go:
  - If `activeRun(s.root) != 0`, die with the existing message `a factory run is already active (pid %d)` (`git.go:257`), plus `; factory attach to follow`.
  - `exe, _ := os.Executable()`; `check(os.MkdirAll(<root>/.factory/logs, 0o755))`; `pid, err := spawnDetached(s.root, exe, os.Args[1:])`; check err.
  - Poll every 100ms for up to 10s until `activeRunLog` returns `pid` with a non-empty log. If `syscall.Kill(pid, 0)` fails first, print the last 20 lines of run-detached.err (use `lastLines`) and `os.Exit(1)`.
  - Print `factory run started in the background (pid N); log: <path>` and `Ctrl-C detaches (the run keeps going); factory attach re-attaches; factory stop stops it`.
  - Catch SIGINT with signal.Notify on a channel; in a goroutine, on a signal print `detached; run continues (pid N)` and `os.Exit(0)`.
  - `followLog(log, os.Stdout, alive, 250*time.Millisecond)` where alive is `activeRunLog` pid == pid; then return.
- Add `"foreground"` to the run command's bools at `main.go:141` and update its usage: `run [--foreground] ...: build ready features until the queue is empty (on a terminal it runs in the background and attaches; --foreground blocks)`.
- README: update the `## How a run works` section (`README.md:69-104`), the Ctrl-C bullet (`README.md:103`) and the Stuck run bullet (`README.md:122`) to describe background-by-default, attach, stop and --foreground.

## Verify
- Run the existing e2e (`test/e2e/run.sh`) through the gate: it invokes `factory run` only with stdout redirected (`test/e2e/run.sh:38,41,53,79`), so stdout is not a terminal, shouldDetach is false and output must be unchanged (AC3).
- Add `TestRunUsageMentionsForeground` in `detach_test.go` (exists from T1): `commands["run"].usage` contains `--foreground`, and `commands["run"].bools` contains `foreground`.

## Constraints
- ~75 lines across 4 files. Don't change non-TTY stdout of `factory run`. Don't touch the runner's signal loop (`runStopSignals`, `run.go:127`).

## Out of scope
- Daemon/IPC, live slot control, changes to factory stop/attach themselves.
