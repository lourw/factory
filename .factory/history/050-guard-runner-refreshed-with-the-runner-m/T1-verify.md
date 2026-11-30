Verdict: PASS

## AC check
- AC1: ✅ `TestRefreshedConcurrentAccess` (refreshed_test.go:12) hammers markRefreshed/wasRefreshed from 8 goroutines × 200 iters on shared state — the exact pattern that races without the mutex (Go's race detector and the runtime concurrent-map-write check both flag unsynchronized map access, so the test is a genuine reproducer, not tautological: it asserts real map contents, `"3:199"` true / `"9:0"` false). `factory test internal/factory/refreshed_test.go` → PASS; full gate PASS.
- AC2: ✅ README.md:179 is inside "## Working on the factory itself" (starts line 155, next heading is "## Not yet") and lists `go test -race ./internal/factory/` as a check after touching runner state.

## Code correctness (static)
- Helpers (run.go:675-686) match the packet verbatim; critical sections touch only the map — no lock re-entry via `log`.
- Both call sites converted: staleGate run.go:651 `r.wasRefreshed(key)`, refreshJob run.go:664 `r.markRefreshed(key)`; bodies/park messages untouched.
- `rg -n 'refreshed\[' internal/factory` shows only newRunner init (run.go:97) and the two helpers — packet step 6 satisfied.
- Field comments updated (run.go:72-73). No scope creep: diff is exactly README + run.go + new test, ~58 lines (test file was mandated).

## Findings (FAIL only if at least one is blocking)
- [nit] Verification gap, not a code defect: the brief asks the verifier to run `go test -race ./internal/factory/`, but my shell permission set blocks `go` directly (only `factory test`/`factory gate`, which don't use `-race` per gate.json). Race-cleanliness is confirmed statically (all `refreshed` access now holds `r.mu`, no re-entrant path). A human should run `go test -race ./internal/factory/` once to close the loop.
