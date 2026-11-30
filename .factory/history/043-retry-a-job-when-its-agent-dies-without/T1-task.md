## Goal
A builder that dies without a return block and leaves no changes is retried instead of blocking the task and parking the item. Give up (today's `blockAndPark`) only after 3 consecutive deaths of the same job.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:42-87`: `runner` struct and `newRunner` (add the map in both). Note acd2e24 added `crashes map[int]int` (line 57, initialised line 86) — a different counter for panicking jobs; your `deaths` map sits next to it and follows the same `r.mu`-guarded pattern (see `runJob`/`crashedOut`, lines 362-389).
- `internal/factory/run.go:847-904`: `buildJob`; the death case is the `default:` branch's (872-882) final `r.blockAndPark(... "builder returned no STATUS block ...")` at line 881.
- `internal/factory/groom_test.go:20-45`: test style using `newTestStore` + `newRunner`.

## Do
1. In the `runner` struct add `deaths map[string]int // "item:label" → consecutive deaths this run`; initialise it in `newRunner` alongside `crashes: map[int]int{}` (line 86).
2. Add `const maxAgentRetries = 3` near the top of run.go (next to `defaultAgentCmd`, line 26).
3. Add:
   ```go
   // agentDied counts a job that ended without its return block. It returns true
   // while the job should be retried, false once it has died maxAgentRetries times in a row.
   func (r *runner) agentDied(it Item, label string) bool
   ```
   Key `fmt.Sprintf("%d:%s", it.ID, label)`. Lock `r.mu` around the map access (jobs run in goroutines). Increment; if the count is < maxAgentRetries, log `"%s %s: agent died without a result; retry %d/%d"` (tag(it), label, n, maxAgentRetries-1) and return true. Otherwise delete the key and return false.
4. Add `func (r *runner) agentAnswered(it Item, label string)` that deletes the key (under `r.mu`).
5. In `buildJob`: right after the `changedDuring` block (861-865, before the `switch` at 867), if `firstWord(out["STATUS"]) != ""` call `r.agentAnswered(it, label)`. In the `default:` branch, before the final `r.blockAndPark(...)` at line 881, add `if r.agentDied(it, label) { return }`. The task is still `todo` (or `failed` in fix mode) so `nextAction` schedules it again. Don't touch the "work left in worktree → continue" path (873-880).

## Verify
- Add `TestAgentDiedRetriesThenGivesUp` in `internal/factory/run_test.go` (new file, `package factory`): `newRunner(newTestStore(t), 1)`, an `Item{ID: 1, Slug: "x"}`, assert `agentDied` returns true, true, false; after `agentAnswered` it returns true again; a different label has its own count.
- `go test ./internal/factory/ -run TestAgentDied`, then `factory gate`.

## Constraints
- ~40 lines across run.go and run_test.go. Don't touch verifyJob/judgeJob (T2), park logic, or the new crash-recovery code from acd2e24 (`crashes`, `crashedOut`, `runJob`'s recover).
