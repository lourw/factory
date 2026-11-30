Verdict: PASS

## AC check
- AC3: ✅ `TestSummaryDecided` (groom_test.go:98-122) proves both halves the packet prescribed: `decidedLines` extracts `DECIDED:` lines minus the `- ` marker (exact-match assert, fails if extraction breaks), and `summary()` emits `decided for you (1)` + the line when `r.decided` is set (fails if the run.go:1442-1447 block is removed). `decidedLines` is placed before `groomJob` (run.go:951), the `decided` field sits right after `planned` (run.go:66), the append in groomJob's ready branch is inside the existing `r.mu` lock (run.go:977-982), and the summary block sits directly after the `planned (N):` block with matching two-space indent style. T2 retry logic untouched; changes confined to the 2 packet files; nothing leaked into board/show.

Ran: `factory test internal/factory/groom_test.go` → PASS; `factory gate --item 53 --task 3` → PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/run.go:979-981`: groomJob's wiring of spec → `r.decided` has no test coverage; the prescribed test sets `r.decided` directly. Scenario: deleting the append loop in groomJob leaves all tests green while AC3's ingestion path silently dies (summary would print nothing). The packet explicitly prescribed this test shape, so not a deviation — a follow-up test that runs groomJob against a spec containing a DECIDED line would close the gap.

Notes: `decidedLines` matches any line containing `DECIDED:` (e.g. also `**DECIDED:**`-style prose), which is exactly what the packet specified. `summary()` reads `r.decided` without the lock, consistent with how it already reads `r.merged`/`r.planned` after workers finish — not a new race.
