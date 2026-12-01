Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/runner.go`: in `readyWithoutPlanning`, replaced the inline todo-without-packet loop (former lines 213-217) with `if len(missingPackets(r.s, it, r.s.tasks(it))) > 0 { return false }`. Surrounding readyProblems/staleCount check and `if dry` block untouched. `missingPackets` is now the only implementation of that scan.
## Tests
- `TestReadyWithoutPlanning` in `internal/factory/groom_test.go`: passes unchanged via `factory test internal/factory/groom_test.go` — still asserts false while a todo task has no packet and true once the packet exists.
- `rg -n 'Status == "todo" && .*getDoc\("task"' internal/factory` matches only scheduler.go:228 inside `missingPackets`.
## Follow-ups
- None.
