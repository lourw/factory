Verdict: PASS

## AC check
- AC1: ✅ TestRunStatusLines asserts idle case (2 lines, line 1 == "  idle") and running case (header contains "pid 42", "1/3 slots busy", "up 2m0"; job line contains "[001 demo] build T1 · builder · "). Header format, per-job line (tag/label/agent/elapsed via reused fmtElapsed), and idle fallback all falsifiable by the test. runningJobs SQL `ORDER BY item_id` gives item-id order. Frame index `now.UnixMilli()/250%10` always in [0,10) for post-1970 times. `factory test` PASS; `factory gate --item 34 --task 1` PASS (format/lint/test/build).

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/runstatus.go:31`: `s.item(...)` calls die() on a missing item, so a stale running_jobs row pointing at a deleted item would kill the attach renderer. Packet prescribed this exact call; a zero-Item fallback would be safer. Scenario: item deleted while a job row lingers → status render exits the process.
- [nit] `internal/factory/runstatus_test.go:36`: job-line assertion stops at "builder · " and never checks the trailing elapsed value or the spinner frame glyph; a broken frame index or job elapsed time would pass. Single-job test also leaves item-id ordering unverified (SQL ORDER BY covers it in practice). Matches packet spec.
