Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/runner.go`: new file (249 lines) — `maxAgentRetries`, `retroItem`, `runner`, `action`, `newRunner`, `tagRe`, `(r *runner) log`, `tag`, `fids`, `startable`, `reload` (old run.go:22-88, 110-142) plus the planning/dry-run block `dryRun`, `groomCandidate`, `retroCandidate`, `readyWithoutPlanning`, `readyPlanned` (old run.go:693-822, the sanctioned overflow move so scheduler.go fits under 400). Own import block (fmt, os, os/exec, path/filepath, regexp, strconv, strings, sync, sync/atomic, time, factory/internal/tui).
- `internal/factory/cmd_run.go`: new file (235 lines) — `installedVersion` (old run.go:90-108), the `// ---- entry` divider through `refresh` (`runStopSignals`, `cmdRun`, `runLoop`, `execFn`, `reexec`, `fmtElapsed`, `statusLines`, `refresh`; old run.go:144-333), and `stopOnDie` (old run.go:824-831, cmdRun's die-safety defer). Own imports (fmt, os, os/signal, path/filepath, sort, strconv, strings, syscall, time, tui).
- `internal/factory/recover.go`: new file (137 lines) — the recovery & summary divider, `recover`, `summary` (old run.go:833-960). Own imports (fmt, strings, tui).
- `internal/factory/scheduler.go`: `git mv` of run.go; what remains is the scheduling section (inFlightCount … markRefreshed/wasRefreshed), 369 lines. Only the import block changed (trimmed to errors, fmt, os, path/filepath, sort, strings, time).
- `internal/factory/run.go`: no longer exists (renamed to scheduler.go).
- `internal/factory/layout_test.go`: new test file.
- `internal/factory/run_test.go`: one-word change at line 67 — `TestNoParkInRunner` now reads `"scheduler.go"` instead of `"run.go"`. No other test touched.
- Move procedure: blocks extracted verbatim with `sed -n` and written with Write; run.go rewritten from the extracted scheduling block after `git mv` (the packet's `sed -i` deletions and direct `gofmt`/`go build` are disallowed by my shell policy — the gate's format+build checks cover them).
## Tests
- `TestRunnerFilesStaySmall` in `internal/factory/layout_test.go`: asserts each of runner.go, scheduler.go, agent.go, jobs.go, merge.go, recover.go, cmd_run.go exists and is ≤ 400 newlines, and that run.go does not exist.
- `factory test internal/factory/...` passes with no existing-test edits except run_test.go:67; full gate PASS on the first attempt (format, lint, test, build).
## Follow-ups
- None. Making nextAction pure and deduplicating the missing-packet scan remain out of scope as stated.
