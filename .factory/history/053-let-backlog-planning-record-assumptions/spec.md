## Problem
Backlog planning (groomJob, internal/factory/run.go) turns two different outcomes into one sticky `planner:` note: the overseer asking a product question, and the overseer saying ready while `readyProblems` still fails. `groomCandidate` then skips the item in every later run until a human runs `factory set --replan`. Most open questions have an obvious low-risk answer, and an incomplete plan usually just needs one more try.

## Acceptance criteria
- **AC1**: the groom brief tells the overseer to pick the least surprising option for an open question, record it in the spec's Assumptions as `- DECIDED: ...`, and return ready; needs-human only when every option is costly to reverse
- **AC2**: when the overseer returns ready but `readyProblems` fails, the item gets no planner note the first time (event `groom-rejected` with the problems) and the next groom brief lists those problems; a second such failure sets the planner note as today
- **AC3**: the run summary lists the `DECIDED:` lines from the specs of items planned and readied this run

## Out of scope
- needs-human handling itself (unchanged: still a sticky planner note).
- Clearing old `groom-rejected` events on `--replan`.

## Assumptions
- DECIDED lines are found anywhere in the spec (lines containing `DECIDED:`), not just under Assumptions.
- "Retry once" counts all `groom-rejected` events for the item, ever.
