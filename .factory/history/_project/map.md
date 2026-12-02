## Stack
Go 1.27 single module `factory` (go.mod at root). Deps: modernc.org/sqlite (pure Go) and golang.org/x/sys (direct; terminal detection in internal/tui). Prefer stdlib; no CLI framework.

## Layout
- `cmd/factory/main.go`: entry, calls `factory.Main()`.
- `assets.go` (root package `factory`): go:embed of `templates/`, `agents/`, `commands/`, `skills/`.
- `internal/factory/`: the whole CLI (package `factory`).
  - `main.go`: hand-rolled arg parser (`parseArgs`, `Args`) and the `commands` table (name → fn, bool flags, group, usage).
  - `store.go`: `Store` embedding `*store.Store` (with `Item`/`Task`/`runningJob` aliases), status lists (`statuses`, `openStatuses`, `mark`), `configKeys`, helpers `fid`, `progress`, `ago`, `orDash`. The only non-test file that may touch `s.db` (layering_test.go); leftover fallible wrappers keep `Err` names (`execErr`, `setStatusErr`, `openStoreErr`).
  - `cmd_must.go`: exiting wrappers over the fallible forms — `die`, `check`, `openStore`, `item`, `items`, `tasks`, `exec`, `git`. Only `cmd_*.go` and `main.go` may call them; `exit_test.go` enforces this.
  - `cmd_human.go`: board, show, review, set, clean, config, stop. `cmd_pm.go`: add/ready/`showItem`. `cmd_gate.go`: gate + `test` (focused tests; `--run` names one) + `fmt` (format fix) + `cmdStats` + `exportItem`. `cmd_land.go`: land + gc. `cmd_install.go`: install. `cmd_stale.go`: stale + `briefRefresh`.
  - Run pipeline (split from the old `run.go`): `cmd_run.go` (`cmdRun`, live `runLoop`), `runner.go` (`runner` struct, `runner.log`, `dryRun`, `storeErr` backoff), `scheduler.go` (slots, `launch`, `nextAction`), `decision.go` (`decision` struct + `apply`), `agent.go` (agent launches, return parsing), `jobs.go` (plan/groom/build/verify/judge/rescope/retro job bodies), `merge.go` (merge job, history staging), `recover.go` (`recover`, `summary`).
  - `backend.go`: agent command templates. `integration.go`, `git.go` (worktrees, run lock, `landFactory`, `gc`; delegates git processes to `internal/gitx`), `stale.go` (packet-ref staleness), `budget.go`, `inline.go`, `install.go` (helpers).
  - `cmd_doc.go`: write/cat/brief. `cmd_import.go`: `factory import`. `cmd_task.go`: task-add/task-set. `cmd_retro.go`: `factory retro`. `version.go`: version.
  - `ui.go`: styling gate — `styled` (true on a TTY) plus plain-or-styled helpers `st`, `stStatus`, `stMark`, `taskBar`, `stKind`, `styleLogLine`, `termCols`; UI copy like `nextFor` lives here, not in store.go. `errstyle.go`: `errLine`/`warnLine` for stderr.
  - `detach.go`, `attach.go`, `runstatus.go`, `land_request.go`: `run` backgrounds itself on a terminal (detached `--foreground` child); `attach` follows the log, `stop` halts; live status block; land requests served by the active run.
  - `history.go`, `history_project.go`, `cmd_history.go`: export/import committed `.factory/history/` (item dirs + project map/lessons/gate/config).
- `internal/store/` (package `store`): SQLite `Store` — schema const + numbered `migrations` run in transactions by `Open`, plus row methods for items, tasks, docs, meta, events, gates and gate runs, agent runs/sessions, running jobs, packet refs, stats and history queries. Returns errors; never exits. Embedded by factory's `Store`.
- `internal/gitx/` (package `gitx`): runs git processes (`Out`, `Run`, `Top`, `BranchExists`, `IsAncestor`, `TreeKey`); knows nothing about the store. The only place that execs git.
- `internal/tui/` (package `tui`): `Enabled`/`Cols` terminal detection (honors `NO_COLOR`, `FACTORY_PLAIN`, TERM=dumb), `Style` SGR helpers, ANSI-aware width, `Table`, `Live` in-place region.
- `templates/*.md`: doc templates (spec, task, bug, map, ...). `agents/`, `commands/`, `skills/factory-feature/SKILL.md`: opencode/claude assets.
- `test/e2e/*.sh`: bash e2e scripts with a stub agent; they grep plain CLI output (e.g. `factory show N | grep 'status: merged'`).

## Key patterns (copy these)
- New command: add an entry to `commands` in `internal/factory/main.go` and a `cmdX(a Args)` func in a `cmd_*.go` file.
- Printing: commands print with `fmt.Printf/Println` straight to stdout; errors via `die(format, ...)`.
- Styling: wrap text in `st(style, s)` (ui.go) — it returns `s` unchanged off a terminal, so plain output stays byte-identical; stderr lines via `errLine`/`warnLine`.
- Formatting helpers return strings so tests can check them: `boardLine`, `reviewLine` (cmd_human.go).
- DB access: command code calls the exiting wrappers in `cmd_must.go` (`s.item`, `s.items`, `s.itemsWithStatus`, `s.tasks`, `s.exec`); the runner and other libraries call the embedded `internal/store` methods (`s.Item`, `s.Items`, `s.Tasks`) or `Err` forms and return the error — the runner logs store errors and backs off (`storeErr`, runner.go) instead of exiting.
- Git: exec git only through `internal/gitx` (`gitx.Out`, `gitx.Run`); `git.go` wraps those for factory use and `cmd_must.go`'s `git()` exits on error.
- Scheduling decisions: `nextAction`/`staleGate` (scheduler.go) compute a `decision` with no side effects; the live loop performs it via `apply` (decision.go), `dryRun` only prints `d.label`.

## Testing
- `go test ./...`; tests live beside code as `*_test.go`, package `factory` in `internal/factory` (white-box); `internal/store` and `internal/gitx` carry their own tests.
- Structure guards in `internal/factory`: `layering_test.go` (only store.go touches `s.db`; git only via gitx; no forwarder methods for embedded lookups) and `exit_test.go` (only `cmd_*.go`/`main.go` may exit).
- Fixtures: `newTestStore(t)` and `addItem(s, title)` in `internal/factory/factory_test.go:570-579`. Example: `internal/factory/review_test.go`.
- In-process `cmdRun` tests need the CLI on PATH: `factoryBin(t)` (`runtest_helpers_test.go`) builds it once per test process.
- Single package: `go test ./internal/factory -run TestName`.
- Plain (non-TTY) output is a contract: agents, skills and e2e scripts parse it. Never change it as a side effect.

## Don't read
- `go.sum`, `.factory/`, `test/e2e/stub-agent.sh` internals unless the task is about e2e.