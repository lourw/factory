Verdict: PASS

## AC check
- AC2: ⚠️ weak test (hold/unhold proven; judging clause implemented but untested)
  - `apply` exists and performs the decision (`decision.go:17-51`); `TestApplyHoldsStaleItem` proves hold sets `r.held` and unhold clears it, both returning nil — it fails if either branch breaks.
  - Judging clause: `decision.go:26-29` does `setStatus(it,"judging","all tasks verified")` + reload, and `apply` returns `d.job` (`decision.go:50`). No caller passes `judging:true` yet (wiring is T3, explicitly out of scope) and no test does, so deleting that branch would not fail any test.
  - Live loop applies decisions: `launch` → `nextAction(it,false)` → `r.apply` (`scheduler.go:293`); dry path only returns `&action{label: d.label}` (`scheduler.go:289-291`) and `dryRun` prints `a.label` with `-` fallback (`runner.go:124-128`).
  - Behavior preservation checked field by field vs the old `staleGate(dry)`: classification via `checkTask(fix=false)` is equivalent (fix only rewrites `Detail`/DB for `shifted`, never changes `State`; `needsModel` ignores `shifted` — `stale.go:212-243`); block passes `Task{N}` but `r.block` uses only `t.N` (`jobs.go:231-235`); log strings byte-identical; order reset→judging→fixRefs→unhold→hold→block matches the packet.

## Findings
- [nit] `internal/factory/decision.go:24-49`: no test exercises `reset`, `judging`, `fixRefs`, or `block` (only hold/unhold per packet). Scenario: a later edit drops the `setStatus` in the judging branch → nothing fails until the live loop mislabels items in T3. Fix: add an `apply(decision{judging:true, job:...})` status assertion when T3 wires it.
- [nit] `internal/factory/decision.go` is a new file, not "In scheduler.go add" as the packet said. Justified: `layout_test.go:12-20` caps scheduler.go at 400 lines and it is at 379, so the packet's literal placement was impossible; builder noted the reason. No action.

Test/gate evidence: `factory gate --item 67 --task 2` PASS (tree-keyed cache matches this exact tree; builder's fresh run 20261201-011822 shows `ok factory/internal/factory`); `factory test internal/factory/groom_test.go` PASS. No debug code, no scope creep beyond decision.go + the stale-branch wiring + the test.
