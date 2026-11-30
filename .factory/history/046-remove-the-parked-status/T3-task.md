## Goal
The docs and the e2e script describe retry → rescope → needs-you instead of parking. T1/T2 already landed: `parked` is no longer a status; a blocked task goes through an overseer rescope job (max 2 per item) and the item then lands in backlog as "needs you". Only docs and scripts are left.

## Read first (only these; use the line ranges)
- `README.md:33-121`: park wording — `rg -n -i park README.md` hits lines 33, 45, 49, 51, 67, 84, 90, 91, 94, 98, 120, 121. Plus line 79: the run diagram's building action list (`building: plan ... | build T(n)`) needs `rescope` appended (no "park" on that line).
- `skills/factory-feature/SKILL.md:59-117`: "large ones park" (68), `factory show` comment (90), "Parked features keep their worktree..." (93), retro mentions (114, 116).
- `test/e2e/stub-agent.sh:13-54`: the case list — add a `rescope)` case.
- `test/e2e/run.sh:54-102`: display grep (54), "C parked" asserts (59-61), parked-worktree / `clean --parked` / `set --status parked` block (95-102).

## Facts from the code (as of T2, 64c97c1)
- needs-you = `status: backlog` with a note starting `needs you:` (store.go `isNeedsYou`/`needsYou`). `parked` is not a status (store.go:47); `factory set --status parked` dies with "bad status".
- After 2 fix rounds the task blocks; the run starts an overseer rescope job (return block `DECISION: rescoped | needs-human`; max 2, run.go `maxRescopes`); `needs-human`, a non-`rescoped` answer, or exhausted rescopes → needs-you with reason `rescope: <REASON>`.
- Run summary prints `needs you (N):` (run.go `summary`); `factory show` prints `note: needs you: ...` and a `worktree:` line — the kept worktree moves to `parked-NNN-slug/` (internal dir name kept).
- Resume: `factory set <id> --status ready` (blocked/failed tasks reset, worktree and branch kept). `factory clean --needs-you` removes needs-you worktrees (branch kept). Judge decides `merge | tasks-added | needs-human`.

## Do
Edit README bottom-up (or re-grep after each edit); line numbers are from HEAD before your edits.
1. README — replace park wording with the shipped flow (fix rounds → blocked task → rescope job ≤2 → backlog "needs you"):
   - 33: "... until the queue is empty or every remaining item needs you or waits on requirements."
   - 45: `show` prints the needs-you note (not "park reason").
   - 49: on a needs-you item, `--status ready` resumes it: blocked and failed tasks reset, kept worktree and branch reused.
   - 51: `clean [--needs-you]` — needs-you worktrees: asks y/N per item on a TTY, keeps them otherwise, `--needs-you` removes them (branch kept).
   - 67: "park reasons" → "needs-you notes".
   - 79: append `| rescope` to the building action list.
   - 84: "summary: merged, needs you (with reasons), waiting, held, remaining; remove the integration worktree".
   - 90: "**Fix rounds → rescope → needs you:** ... After 2 fix rounds the task is blocked and the item goes to an overseer rescope job (at most 2); anything it can't replan — or a `needs-human` answer — lands in backlog with a `needs you: ...` note. A builder `blocked`/`failed` result blocks the task too; a missing STATUS block with changes left gets a continue round (see Troubleshooting), without changes it blocks."
   - 91: judge decision `park` → `needs-human`.
   - 94: unresolvable merge → "the merge is aborted and the item goes back to backlog as needs-you".
   - 98: `parked-NNN-slug/` hosts needs-you items (internal name kept); they keep the worktree until `factory clean --needs-you`.
   - 120: "**Needs-you feature:** `factory show <id>` gives the reason and the worktree path ... then `factory set <id> --status ready`."
   - 121: budget: after the rescope rounds the item "needs you" instead of "parks".
2. SKILL.md: 68 "large ones park" → "large ones fail, get rescoped, and end up needing you"; 90 comment → "needs-you note"; 93 → "Needs-you items sit in backlog with their worktree kept for inspection. Fix the cause (often a refresh, below), then `factory set <id> --status ready`."; 114 "park reasons" → "needs-you notes"; 116 "same park reason" → "same needs-you reason".
3. stub-agent.sh: add before the `resolve)` case:
   `rescope)\n  printf 'DECISION: needs-human\nREASON: stub\n' ;;`
   so the FAILVERIFY item C goes needs-you on its first rescope.
4. run.sh:
   - 54: `parked` → `needs you` in the display grep.
   - 59: `assert "C needs you" "factory show $C | grep -q 'status: backlog' && factory show $C | grep -q 'needs you:'"`
   - 61: `assert "summary lists needs-you C" "grep -q 'needs you (1)' $SP/run2.out"`
   - 95-99: rename labels to needs-you; keep the `$WT/parked-00$C-failverify-three` path checks (internal dir name kept); change 96-97 to `echo "== clean --needs-you"` and `factory clean --needs-you`.
   - 100-101: keep the `factory set $C --status ready` assert, relabel to "set --status ready resumes it (back to the queue; next run gives it a slot)".
   - 102: delete `factory set $C --status parked` (parked is no longer a status; C stays ready for the later board asserts).

## Verify
- `bash test/e2e/run.sh` passes (it builds and uses the local factory binary; see the top of the script).
- `factory gate`.

## Constraints
- Docs + scripts only; no Go changes.
- Out of scope: the other `test/e2e/*.sh` scripts (their display-only `parked` greps and budget.sh's negative `! grep parked` still pass as-is) and documenting `factory set --replan` (a planner-feature flag).
