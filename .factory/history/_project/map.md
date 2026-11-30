## Stack
Go 1.27 single module `factory` (go.mod at root). Only dep: modernc.org/sqlite (pure Go). golang.org/x/sys is in go.sum (indirect). Prefer stdlib; no CLI framework.

## Layout
- `cmd/factory/main.go`: entry, calls `factory.Main()`.
- `assets.go` (root package `factory`): go:embed of `templates/`, `agents/`, `commands/`, `skills/`.
- `internal/factory/`: the whole CLI (package `factory`).
  - `main.go`: hand-rolled arg parser (`parseArgs`, `Args`) and the `commands` table (name → fn, bool flags, group, usage).
  - `store.go`: SQLite `Store`, schema, `Item`/`Task`, status lists (`statuses`, `openStatuses`, `mark`), helpers `die`, `check`, `fid`, `progress`, `ago`, `orDash`, `nextFor`.
  - `cmd_human.go`: board, show, review, set, clean, config. `cmd_pm.go`: add/ready/`showItem`. `cmd_gate.go`: gate + `cmdStats` + `exportItem`.
  - `run.go`: the scheduler (`runner`, `runner.log`, `summary`). `backend.go`: agent command templates. `integration.go`, `git.go`, `tags.go`, `stale.go`, `budget.go`, `inline.go`, `install.go`.
  - `cmd_doc.go`: write/cat/brief. `cmd_import.go`: `factory import`.
- `templates/*.md`: doc templates (spec, task, bug, map, ...). `agents/`, `commands/`, `skills/factory-feature/SKILL.md`: opencode/claude assets.
- `test/e2e/*.sh`: bash e2e scripts with a stub agent; they grep plain CLI output (e.g. `factory show N | grep 'status: merged'`).

## Key patterns (copy these)
- New command: add an entry to `commands` in `internal/factory/main.go` and a `cmdX(a Args)` func.
- Printing: commands print with `fmt.Printf/Println` straight to stdout; errors via `die(format, ...)`.
- Formatting helpers return strings so tests can check them: `boardLine`, `reviewLine` (cmd_human.go).
- DB access: `s.db.QueryRow(...)`, `s.exec(...)`, `s.items(...)`, `s.itemsWithStatus(sts)`, `s.tasks(it)`.

## Testing
- `go test ./...`; tests live beside code as `internal/factory/*_test.go`, package `factory` (white-box).
- Fixtures: `newTestStore(t)` and `addItem(s, title)` in `internal/factory/factory_test.go:401-415`. Example: `internal/factory/review_test.go`.
- Single package: `go test ./internal/factory -run TestName`.
- Plain (non-TTY) output is a contract: agents, skills and e2e scripts parse it. Never change it as a side effect.

## Don't read
- `go.sum`, `.factory/`, `test/e2e/stub-agent.sh` internals unless the task is about e2e.