Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: added `briefRescope` (rescope brief: header, budget, worktree, AC block, one line per task with status/fix rounds/note, packet + last verify findings per blocked task, diffstat vs factory with briefJudge truncation, code map, project lessons, replan job instructions, split/add/drop commands, `DECISION: rescoped | needs-human` return block); `cmdBrief` gained a `rescope` case and `rescope` was added to the kind lists in the `need` hint and the `default` die message.
- `agents/factory-overseer.md`: added `rescope` to the brief list in the Jobs intro line and one rescope bullet; other bullets untouched.
- `internal/factory/brief_test.go`: added `TestBriefRescope`.
## Tests
- `TestBriefRescope` in `internal/factory/brief_test.go`: item with AC1, T1 verified, T2 blocked (fixes=2, `- [blocking] boom` verify doc, packet); asserts output contains `Rescope brief`, `**AC1**: x`, `fix rounds: 2`, `boom`, `--status dropped`, `DECISION: rescoped | needs-human`. No git dependency (diffstat section dropped when empty).
## Follow-ups
- Intro list order is `plan|groom|judge|resolve|rescope` (appended) because the existing `TestOverseerKnowsGroom` requires the literal substring `plan|groom|judge|resolve`; inserting between judge and resolve would have required editing that test, which is out of scope.
- Nothing in run.go dispatches the rescope job yet (packet said don't touch run.go); wiring it when retries run out is a separate task.
