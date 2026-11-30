Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `deaths map[string]int` field to `runner` (next to `crashes`, mu-guarded) and initialised it in `newRunner`; added `const maxAgentRetries = 3` near `defaultAgentCmd`; added `agentDied` (increments the "item:label" death count under `r.mu`, logs `agent died without a result; retry n/2` and returns true while below the limit, deletes the key and returns false on the 3rd consecutive death) and `agentAnswered` (deletes the key under `r.mu`); in `buildJob`, call `agentAnswered` when a non-empty STATUS word is present, and in the `default:` death branch call `agentDied` and return (leaving the task todo/failed for re-scheduling) before the final `blockAndPark`. The "work left in worktree → continue" path is untouched; logging happens outside the lock since `r.log` takes `r.mu` itself.
- `internal/factory/run_test.go`: new file with `TestAgentDiedRetriesThenGivesUp`.
## Tests
- `TestAgentDiedRetriesThenGivesUp` in `internal/factory/run_test.go`: proves agentDied returns true, true, false over three consecutive deaths, resets after giving up, resets after `agentAnswered`, and that a different label keeps its own count. Written first and seen failing (build failure) before implementing.
- `factory test internal/factory/run_test.go`: PASS. `factory gate --item 43 --task 1`: PASS (format, lint, test, build) — full package tests still green.
## Follow-ups
- T2 (verifyJob/judgeJob death handling) intentionally not touched, per packet.
- An unrecognized non-empty STATUS word (e.g. "DONE" is handled by firstWord's lowercasing, but a word like "maybe") falls into the `default:` branch, where agentAnswered has already reset the count and agentDied then still counts it as a death; this follows the packet's prescribed placement exactly and matches its semantics (no recognized return block = death for retry purposes).
