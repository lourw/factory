## Goal
Each `r.s.park(...)` call in the runner moves to `r.block(it, t, reason)` (task-level, gets rescoped) or `r.s.needsYou(it, reason)` (item-level).

## Read first (only these; use the line ranges)
- `internal/factory/run.go:394-428`: `startFeature`: worktree and setup failures (413, 421) → `needsYou`
- `internal/factory/run.go:538-547` + `613-616`: `nextAction`'s local `park` closure ("no tasks", "no runnable task (dependency cycle?)") → item-level `needsYou`; match the existing needs-you style at 599-611 (dry label `"needs you: " + reason`, log `"%s needs you: %s"`)
- `internal/factory/run.go:660-681`: `staleGate` "still stale after refresh" (662) and `refreshJob` DECISION park (676) → `r.block(r.reload(it), t, reason)`
- `internal/factory/run.go:925-948`: `planJob` park / missing packets → `needsYou`
- `internal/factory/run.go:1141-1174`: `judgeJob` park, tasks-added-but-none, no DECISION → `needsYou`
- `internal/factory/run.go:1230-1288`: merge-factory failure, unresolved conflict, squash merge/commit failure → `needsYou`
- `internal/factory/integration.go:23-34`: `gateFailedAfterMerge` existing integration task → `needsYou`
- Routing already exists; don't change it: `r.block` at `run.go:1096`, `Store.needsYou` at `store.go:674`, blocked→rescope at `run.go:599-611`
- `rg -n 's\.park\(' internal/factory/` to confirm none remain outside `cmd_human.go:410`, `factory_test.go:463` (tests Store.park directly), and `Store.park` itself

## Do
1. Change each call site. Keep the reasons. Change the log lines from `parked` to `needs you` / `blocked`. Keep the merge-path cleanup (`merge --abort`, `reset --hard`) exactly as is.
2. The `judgeJob` case: accept `"park"` and `"needs-human"` in the same case.
3. Same for `planJob` and `refreshJob`: treat `park` and `needs-human` the same.
4. Leave `Store.park` itself (cmd_human.go still uses it until the next item).

## Verify
- Add `TestNoParkInRunner` in `internal/factory/run_test.go`: read `run.go` and `integration.go` with `os.ReadFile` and fail if either contains `.park(`.
- `factory gate`.

## Constraints
- ~45 changed lines. Pure call-site swaps; no new behaviour beyond the routing in the spec.
