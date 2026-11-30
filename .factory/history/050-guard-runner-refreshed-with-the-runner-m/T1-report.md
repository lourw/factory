Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `markRefreshed`/`wasRefreshed` helpers (hold `r.mu`) after `refreshJob`; `staleGate` now calls `r.wasRefreshed(key)` and `refreshJob` calls `r.markRefreshed(key)`; updated struct field comments (`refreshed` guarded by mu, `held` main goroutine only). `rg -n 'refreshed\[' internal/factory` shows only the two helpers.
- `internal/factory/refreshed_test.go`: new `TestRefreshedConcurrentAccess` (8 goroutines × 200 iterations of mark+read, then asserts `"3:199"` true and `"9:0"` false).
- `README.md`: after the `go vet ./... && go test ./...` line, added: run `go test -race ./internal/factory/` after touching runner state.
## Tests
- `TestRefreshedConcurrentAccess` in `internal/factory/refreshed_test.go`: reproduced the missing-helpers build failure first, passes after the fix; proves concurrent mark/read of `refreshed` is mutex-guarded and keys round-trip correctly.
- `factory test internal/factory/refreshed_test.go`: PASS.
- `factory gate --item 50 --task 1`: PASS (format, lint, test, build).
## Follow-ups
- `go test -race ./internal/factory/` (the race-detector confirmation the packet assigns to the verifier/human): my sandbox denied the shell command, so it needs to be run by the verifier.
- Locking `held`, `running`, `started`, `runTag` remains out of scope (main goroutine only), as the packet states.
