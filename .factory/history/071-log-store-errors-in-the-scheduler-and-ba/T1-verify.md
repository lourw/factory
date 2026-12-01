Verdict: PASS

## AC check
- AC1: ⚠️ weak test — helper half is proven (TestStoreErrBacksOffAndStops: storeErr(err) → backingOff() true; nil → false; backingOff false before any error). The runLoop half (cmd_run.go:139 guard, :146-164 wait-out-backoff instead of break) is implemented per packet but has no test; the closed-DB activate/launch wiring is deferred to T2/T3 (scheduler.go untouchable per packet). Manual trace: no busy-spin, no deadlock (mu released before r.log), first Ctrl-C → stopping → next iteration breaks, second Ctrl-C → killAll → breaks. Correct, just unproven.
- AC2: ✅ TestStoreErrBacksOffAndStops — 5 consecutive storeErr calls → stopping.Load() true and log contains "stopping: 5 store errors in a row"; storeOK() → storeErrs == 0; next error → storeErrs == 1. Threshold, stopping log, and reset all fail-if-broken. (storeOK has no production caller yet — expected, T2/T3 wire it per packet.)

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/cmd_run.go:146`: the new backingOff wait/continue path in runLoop is untested; a future refactor dropping the `!r.backingOff()` guard (:139) or the wait would keep the suite green and silently revert to exiting the run during transient store errors. Fix: extract the wait decision into a small testable helper in a follow-up.
- [nit] `internal/factory/run_store_err_test.go:27`: test never asserts backingOff() decays — set r.backoffUntil directly (or shorten storeBackoff via a var) and assert it goes false, proving the 5s window rather than just "true now".
- [nit] `internal/factory/cmd_run.go:152-161` duplicates the sigc block at :170-179 verbatim (packet asked for "same handling", so per-spec, but a stopSignal(sigc) helper would keep the two from drifting).

Constraint check: diff touches only runner.go, cmd_run.go, new test — scheduler.go/jobs.go untouched as required. storeErr log formats match packet ("%s store error (%s): %v; backing off 5s", tag omitted for ID==0). No leftover debug code. Tests not tautological. Total diff (~130 lines incl. 59-line test) exceeds the ~60-line estimate, but content is exactly what was asked (gofmt struct realignment inflates runner.go churn); scope is clean.

Evidence: `factory test internal/factory/run_store_err_test.go` → PASS; `factory gate --item 71 --task 1` → PASS (format, lint, test, build).
