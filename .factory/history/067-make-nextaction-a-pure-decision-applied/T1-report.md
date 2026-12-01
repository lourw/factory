Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/scheduler.go`: added `missingPackets(s *Store, it Item, ts []Task) []string` next to `nextAction` (the single copy of the todo-without-packet scan); `nextAction` now calls `missing := missingPackets(r.s, it, ts)`, the `if len(missing) > 0` block unchanged
- `internal/factory/jobs.go`: `planJob` now calls `missing := missingPackets(r.s, it, r.s.tasks(it))`, rest unchanged
- `internal/factory/groom_test.go`: added `TestMissingPackets`
## Tests
- `TestMissingPackets` in `internal/factory/groom_test.go`: item with T1 (todo, packet via `putDoc`), T2 (todo, no packet), T3 (verified, no packet) → `missingPackets(s, it, s.tasks(it))` == `["T2"]`. Failed before the helper existed (compile error), passes after.
- `factory test internal/factory/groom_test.go`: PASS
- `factory gate --item 67 --task 1`: PASS on all four checks
## Follow-ups
- The packet's verify command `factory test internal/factory` resolves to `./internal` ("no Go files") in this wrapper; use a test file path (e.g. `internal/factory/groom_test.go`) or a `./internal/factory`-style package path instead.
- Decision type for nextAction: out of scope, not touched.
