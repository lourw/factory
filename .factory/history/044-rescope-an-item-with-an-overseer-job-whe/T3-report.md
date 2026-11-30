Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: renamed `blockAndPark` → `block` (task UPDATE + event kept, `s.park` dropped, logs `"%s T%d blocked: %s"`); updated all 4 callers (buildJob x3, failRound). In `nextAction`, the `fixes >= 2` branch now marks the task blocked (DB + in-memory `ts` snapshot) and `continue`s instead of returning park, so the blocked handling below runs; the blocked loop replaces parking with: `it.Rescopes >= maxRescopes` (const 2) → dry returns a `"needs you: ..."` label, else `s.needsYou(...)` + log + nil; otherwise returns a `rescope` action calling the new `rescopeJob`. Added `rescopeJob`: runs the `factory-overseer` job (`factory brief rescope <id>` in the feature worktree); death → `agentDied` retry without counting; increments `items.rescopes`, reloads; if DECISION != `rescoped` or any task is still blocked → `s.needsYou(it, "rescope: "+REASON)`; else resets `fixes=0` on todo tasks, adds a `"rescoped: <reason>"` event and logs `"%s rescoped (%d/%d): %s"`.
- `internal/factory/run_test.go`: added `TestNextActionRescopesBlocked` (imports `strings`).
## Tests
- `TestNextActionRescopesBlocked` in `internal/factory/run_test.go`: building item with T1 `blocked` → dry `nextAction` label `rescope`; with `rescopes=2` → label starts with `needs you`; T1 `failed` with `fixes=2` (dry) → label `rescope`. Failed first (got `park: ...`), passes after the change.
## Follow-ups
- `test/e2e/run.sh` still asserts "C parked" for the FAILVERIFY item; per the packet it is not in the gate and is left to the later item that handles the remaining `s.park` call sites (worktree/setup/refresh/judge/merge also left alone).
- The rescope event uses kind `"item"` with n=0 (packet didn't dictate a kind; matches the `status` event convention).
