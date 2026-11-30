## Problem
When an agent process dies or gets cut off before printing its return block (builder with no STATUS and a clean worktree, verifier with no VERDICT, judge with no DECISION), `factory run` parks the item (or spends a fix round), and the user has to run `factory set <id> --status ready` by hand. These are transient failures: the job should just run again.

## Acceptance criteria
- **AC1**: a builder that returns no STATUS block and leaves a clean worktree doesn't block the task or park the item; the task stays `todo` so the next tick rebuilds it, until the same job has died 3 times in a row
- **AC2**: a verifier with no VERDICT block or a judge with no DECISION block is retried in place (task stays `built`, item stays `judging`) without using a fix round or parking, until the same job has died 3 times in a row
- **AC3**: after the 3rd consecutive death of the same job, the existing give-up path runs (builder: task blocked; verifier: fail round; judge: today's no-DECISION handling)

## Out of scope
- Rescoping or removing the parked status (follow-up items).
- Builder with no STATUS but uncommitted changes: keeps today's "continue" fix round.
- Persisting death counts across runs (in-memory per run is enough).

## Assumptions
- Retry limit is a constant `maxAgentRetries = 3`; no config key.
- A job is identified by "item id + job label" (e.g. `7:build T2`); any parsed return block resets its count.
