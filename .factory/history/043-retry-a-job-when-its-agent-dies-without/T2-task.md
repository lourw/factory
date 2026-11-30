## Goal
A verifier with no VERDICT and a judge with no DECISION get retried (up to the T1 limit) instead of using a fix round or parking.

## Read first (only these; use the line ranges)
- `internal/factory/run.go`: `agentDied` / `agentAnswered` (added by T1)
- `internal/factory/run.go:904-937`: `verifyJob`; the death case is `out["VERDICT"] == ""`
- `internal/factory/run.go:960-986`: `judgeJob`; the death case is the `default:` branch ("judge returned no DECISION block")

## Do
1. `verifyJob`: label is `fmt.Sprintf("verify T%d", t.N)` (store it in a local `label`). After the `changedDuring` check: if `out["VERDICT"] == ""` and `r.agentDied(it, label)` → return (task stays `built`; nextAction verifies it again). Otherwise, when VERDICT is present, call `r.agentAnswered(it, label)` and keep today's flow. Once retries are exhausted, fall through to today's `failRound` with "verifier returned no VERDICT block".
2. `judgeJob`: label `"judge"`. Before `switch firstWord(out["DECISION"])`: if `out["DECISION"] == ""` and `r.agentDied(it, "judge")` → return (item stays `judging`; nextAction schedules judge again). If DECISION is present, call `r.agentAnswered(it, "judge")`. Keep the `default:` branch for the exhausted case.
3. Careful: the judge's early `!allVerified` path (tasks added) runs before the DECISION check; leave it as is.

## Verify
- Extend `TestAgentDiedRetriesThenGivesUp` in `internal/factory/run_test.go` with labels `"verify T1"` and `"judge"` to show they count independently of `"build T1"`.
- `factory gate`.

## Constraints
- ~25 lines in run.go. Don't change failRound, blockAndPark or park.
