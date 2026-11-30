Verdict: PASS

## AC check
- AC2: ✅ TestGroomJobRetriesIncompletePlanOnce drives the real groomJob with a mocked agent (FACTORY_AGENT_CMD returns ready on a specless item so readyProblems fails). Asserts: first failure → ParkReason=="" and status stays backlog, exactly one groom-rejected event containing "no spec"; briefGroom contains "Previous attempt" and the problems; second failure → ParkReason starts with "planner:". Not tautological: removing the retry branch (run.go:969-975), the brief section (cmd_doc.go:636-639), or the n==0 guard (unbounded retry) each fails a distinct assertion.

## Evidence
- factory test internal/factory/groom_test.go → PASS (test_focused = `go test ./$(dirname {})`, runs the package).
- factory gate --item 53 --task 2 → GATE: PASS (test = `go test ./...` cached against this tree, so the new test compiles and passes in-suite).
- lastEvent SQL matches packet; events.id is INTEGER PRIMARY KEY so ORDER BY id DESC is correct; COALESCE handles the zero-row case (COUNT=0, msg="").
- briefGroom: retry section placed right after Tasks; joinParts skips empty parts, so briefs without the event are unchanged.
- Scope: ~45 lines / 4 files as constrained; groomCandidate, summary, needs-human untouched; no --replan clearing (out of scope); no debug leftovers.

## Findings
- [nit] `internal/factory/store.go:392`: lastEvent ignores the Scan error while the store convention (s.exec) is check(err). Failure mode is benign (n=0 → one retry allowed, msg=""), but consider check(err) for consistency.
