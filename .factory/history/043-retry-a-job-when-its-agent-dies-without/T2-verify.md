Verdict: PASS

## AC check
- AC2: ✅ verifyJob (run.go:957-964): empty VERDICT → agentDied true on deaths 1-2 → returns before any UPDATE/failRound; task stays `built` and nextAction re-verifies (run.go:511-515). judgeJob (run.go:1015-1021): empty DECISION → agentDied true → returns before the switch; item stays `judging` and nextAction re-schedules judge (run.go:533). No fix round, no park. TestAgentDiedRetriesThenGivesUp proves per-label counting ("verify T1"/"judge" independent of "build T1") and the 3-strike bound; it is not tautological (shared-key regression trips Fatalf).
- AC3: ✅ 3rd consecutive death → agentDied false → verifyJob falls through to the pre-existing failRound "verifier returned no VERDICT block"; judgeJob falls through to today's `default:` park "judge returned no DECISION block"; builder give-up (T1) untouched.

## Findings
- [nit] run.go:957,1015: the death-case wiring in verifyJob/judgeJob is exercised only by code inspection; deleting either block would not fail any test (no seam to fake r.agent spawning). Packet's Verify section scoped tests to the counter extension, which is present and meaningful.
- [nit] run.go:1004-1008: the judge's `!allVerified` early return never calls agentAnswered("judge"), so a nonzero judge death count can persist across a judge that answered by adding tasks. Prescribed by packet ("leave as is"); edge case only.

Constraints: ~16 added lines in run.go (≤25); failRound/blockAndPark/park untouched; no debug leftovers; no scope creep. `factory test run_test.go` PASS; `factory gate --item 43 --task 2` PASS (format, lint, test, build).
