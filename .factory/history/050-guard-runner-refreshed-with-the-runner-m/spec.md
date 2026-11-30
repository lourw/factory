## Repro
1. `factory run` with a stale packet, so `staleGate` queues a `refresh T<n>` job.
2. `refreshJob` runs in a job goroutine and writes `r.refreshed[key] = true` (run.go ~525) without holding `r.mu`.
3. Meanwhile the main loop calls `nextAction` → `staleGate`, which reads `r.refreshed[key]` (run.go ~512).

## Expected
Map access is synchronized; `go test -race` reports nothing.

## Actual
Unsynchronized concurrent map read/write: a data race (can crash with "concurrent map read and map write").

## Suspected area
- `internal/factory/run.go:510-532` (`staleGate` tail, `refreshJob`)
- `internal/factory/run.go:42-70` (`runner` fields: `refreshed`, `held`)

## Acceptance criteria
- **AC1**: a regression test reproduces the bug and passes after the fix
- **AC2**: README's "Working on the factory itself" section lists `go test -race ./internal/factory/` as a check to run

## Out of scope
- Changing the gate config
- `held`: only the main goroutine reads and writes it (staleGate, nextAction, summary), so it needs no lock
- staleGate's park calls (being rewritten by items 045/046)
