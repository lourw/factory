Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: `verifyJob` — stored the job label in a local `label`; after the `changedDuring` check, an empty `out["VERDICT"]` calls `r.agentDied(it, label)` and returns on retry (task stays `built`, nextAction verifies again, no fix round used); a present VERDICT calls `r.agentAnswered(it, label)`. Exhausted retries fall through to today's `failRound` with "verifier returned no VERDICT block". `judgeJob` — before the `switch firstWord(out["DECISION"])`, an empty `out["DECISION"]` calls `r.agentDied(it, "judge")` and returns on retry (item stays `judging`); a present DECISION calls `r.agentAnswered(it, "judge")`. The `!allVerified` early path and the `default:` give-up branch (park "judge returned no DECISION block") are untouched, as are failRound/blockAndPark/park.
- `internal/factory/run_test.go`: extended `TestAgentDiedRetriesThenGivesUp`.
## Tests
- `TestAgentDiedRetriesThenGivesUp` in `internal/factory/run_test.go`: extended with labels `"verify T1"` and `"judge"` — each gets 2 retries and gives up on the 3rd consecutive death, counting independently of `"build T1"`. `factory test internal/factory/run_test.go` PASS; `factory gate --item 43 --task 2` PASS.
## Follow-ups
- A non-empty but unrecognized DECISION word (e.g. "maybe") resets the death count via `agentAnswered` then parks via `default:` — same semantics T1 established for an unrecognized STATUS word; the packet prescribed this placement exactly.
- The verify/judge retry wiring itself (return-then-reschedule through nextAction) is exercised only by e2e, not unit tests; the packet's verification named only the counter test.
