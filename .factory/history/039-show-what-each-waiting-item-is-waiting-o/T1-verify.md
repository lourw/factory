Verdict: PASS

## AC check
- AC1: ✅ TestWaitingNote asserts nextFor(s,b)=="waits on 001 (starts automatically once they merge)" for a ready item with an unmet req, "blocked: requires parked 001" after parking the req, exact "blocked: requires dropped 001", and waitingNote=="" once merged. store.go waitingNote queries live status per unmet id; nextFor gates on status=="ready" at the top (store.go:489-513). Test would fail on any string or logic regression.
- AC2: ✅ TestShowRequiresLine asserts exact "requires: 001 ready" for the requiring item and "" for the item without requires. requiresLine (cmd_pm.go:134-154) joins fid+status in Requires order; showItem prints it right after the parked block (cmd_pm.go:167-169). Plain-exact assertion is valid because st() returns text unchanged on non-TTY (ui.go:15-21), matching the packet's TTY-styling instruction.

## Verification performed
- `factory test 'TestWaitingNote|TestShowRequires'` → PASS (executed live).
- `factory gate --item 39 --task 1` → PASS (format, lint, test, build).

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/requires_test.go:73`: parked-case assertion uses strings.HasPrefix rather than full equality, so trailing garbage after "blocked: requires parked 001" would still pass. Packet prescribed this exact assertion, so not a deviation.
- [nit] `internal/factory/requires_test.go:66`: only single-id "waits on 001" is exercised; the multi-id "waits on 004, 006" example in AC1 relies on pre-existing fids() (explicitly out of scope, unchanged) — low risk.

## Notes
- Scope clean: 3 files, ~50 lines, matches packet's Do; no changes to unmetRequires/fids; no debug leftovers; stdlib only.
- Correctness spot-checks: deleted-requirement row is skipped safely; nextFor ready-branch precedes backlog branch (statuses exclusive, no conflict); other nextFor consumers (board, cmd_human.go:251) show the new note, which is the stated goal.
