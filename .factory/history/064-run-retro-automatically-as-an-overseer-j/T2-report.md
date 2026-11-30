Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `retroJob()` (overseer job in `r.factoryWT`; on `DECISION: unchanged` bumps the map doc's `updated` via `UPDATE docs ... WHERE item_id=0 AND task_n=0 AND kind='map'`; logs `map <decision>: <reason>`). `launch` appends the retro action (prio 4, label "retro", `fn: r.retroJob`) after the groomCandidate block and sets `r.retroDone = true` when launched. `dryRun` prints `would run retro (overseer)` when `retroCandidate() && free > 0`. Updated the `prio` comment on `action` (`4 retro`).
- `internal/factory/retro_test.go`: added `TestRetroJobUnchangedBumpsMap`; added `path/filepath` import.
## Tests
- `TestRetroJobUnchangedBumpsMap` in `internal/factory/retro_test.go`: with 5 merged items since the map timestamp, proves `dryRun` prints `would run retro` and that `retroJob` with a `DECISION: unchanged` agent answer bumps the map's `updated` past 1 so the map stops counting as stale. Failed before the change (build failure), passes after.
## Follow-ups
- Retro is not shown in the run summary (explicitly out of scope for T2).
