Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/run.go`: added `readyWithoutPlanning(it Item, dry bool) bool` after `groomCandidate`. It runs `specRequires` on the spec and, when not dry and ids are found, merges them into `it.Requires` via `parseRequires` (on success: UPDATE items.requires/updated, put the cleaned spec back, emit a `doc` event `requires from spec: <req>`, reload the item; on error both spec and requires are left untouched). Returns false if `readyProblems` is non-empty, `staleCount > 0`, or any todo task has no `task` doc. Dry returns true at that point; non-dry sets status ready with reason "readied without planning", appends `fid(id)+" "+title` to `r.planned` under `r.mu`, logs `<tag> ready without planning (<n> tasks)`.
- `internal/factory/groom_test.go`: added `TestReadyWithoutPlanning`.
## Tests
- `TestReadyWithoutPlanning` in `internal/factory/groom_test.go`: proves a todo task without a packet blocks readying yet the Requires line is still moved into `requires` and stripped from the spec; with the packet present, dry returns true and leaves status backlog, non-dry returns true and readies the item; an item with no spec returns false.
- `factory test internal/factory/groom_test.go`: PASS. `factory gate --item 60 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- Out of scope, not done: nothing calls `readyWithoutPlanning` yet — wiring into the scheduler and dry-run output is T3. `groomJob` untouched, as instructed.
- Decisions the packet didn't dictate: the missing-packet check runs after the readyProblems/staleCount short-circuits (cheaper checks first); `parseRequires` failure (e.g. unknown or self id in the spec line) silently leaves spec and requires untouched and the item then falls through to the normal problem checks, per "on error leave both untouched".
