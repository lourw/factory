## Goal
`factory run` starts the retro overseer job when `retroCandidate` says so, and `--dry-run` reports it.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:87-92` (`action`: prio comment)
- `internal/factory/run.go:516-556` (`launch`): how the `plan backlog` action is appended (529-531) and marked `r.groomed` when launched (551-553)
- `internal/factory/run.go:718-746` (`dryRun`): the `would plan (overseer)` line (743-744)
- `internal/factory/run.go:1048-1079` (`groomJob`): overseer job shape (`r.agent(..., r.factoryWT)`, `firstWord(out["DECISION"])`)
- `internal/factory/store.go:700-706` (`docUpdated`) and `:714-718` (`putDoc`: docs table columns)
- `retroCandidate`, `retroItem`, `retroDone` from T1

## Do
1. Add:
   ```go
   // retroJob asks the overseer to refresh the code map and lessons. "unchanged" bumps the map's
   // timestamp so the map stops counting as stale.
   func (r *runner) retroJob()
   ```
   `out, alive := r.agent("factory-overseer", retroItem, "retro", "retro", r.factoryWT)`; return if `!alive`. `d := firstWord(out["DECISION"])`; if `d == "unchanged"`: `r.s.exec("UPDATE docs SET updated=? WHERE item_id=0 AND task_n=0 AND kind='map'", now())`. Log `r.log("%s map %s: %s", tag(retroItem), orDash(d), orDash(out["REASON"]))`.
2. `launch`: after the `groomCandidate` block (run.go:529-531), `if r.retroCandidate() { acts = append(acts, action{prio: 4, it: retroItem, label: "retro", fn: r.retroJob}) }`. In the launch loop next to `if a.label == "plan backlog"` (run.go:551), add `if a.label == "retro" { r.retroDone = true }`. Update the `prio` comment on `action` (run.go:88) (`4 retro`).
3. `dryRun`: after the `would plan` line (run.go:744), `if r.retroCandidate() && free > 0 { fmt.Printf("  %s   would run retro (overseer)\n", tag(retroItem)) }`.

## Verify
- Add test `TestRetroJobUnchangedBumpsMap` in `internal/factory/retro_test.go`:
  - `os.MkdirAll(filepath.Join(s.root, ".factory", "logs", "jobs"), 0o755)`; `t.Setenv("FACTORY_AGENT_CMD", "printf 'DECISION: unchanged\\nREASON: ok\\n'")`; `s.putDoc("map", "m", 0, 0)`; `s.exec("UPDATE docs SET updated=1 WHERE kind='map'")`.
  - `r := newRunner(s, 1)`; `r.factoryWT = t.TempDir()`; `r.retroJob()`; `s.docUpdated("map", 0, 0) > 1`.
  - Add 5 merged items after ts 1 (events at ts 2) before the job, and assert `captureStdout(t, func() { newRunner(s, 1).dryRun() })` contains `would run retro` before running `retroJob`.
- `factory test internal/factory/retro_test.go`, then `factory gate`.

## Constraints
- Expected size: ~45 changed lines across 2 files.
- Don't touch the brief, `groomJob`, or `summary`.

## Out of scope
- Showing retro in the run summary.
