## Goal
One runner method that moves "Requires item NNN" lines into `requires`, checks the plan is complete, and readies the item; in dry mode it only reports whether it would.

## Read first (only these; use the line ranges)
- `internal/factory/run.go:942-1017` (`planJob`, `groomJob`): missing-packet loop to copy; how groomJob readies an item and appends to `r.planned` under `r.mu`
- `internal/factory/cmd_pm.go:281-325` (`readyProblems`)
- `internal/factory/stale.go:245-257` (`staleCount`)
- `internal/factory/cmd_human.go:433-439`: how `factory set --requires` validates and writes requires
- `internal/factory/groom_test.go:1-41`: test patterns (`newTestStore`, `addItem`, `newRunner`)

## Do
Add to run.go after `groomCandidate` (run.go:744-762):
```go
// readyWithoutPlanning readies a backlog item whose plan is already complete, so it needs no
// groom job. Unless dry, it first moves "Requires item NNN" spec lines into requires.
func (r *runner) readyWithoutPlanning(it Item, dry bool) bool
```
1. `ids, rest := specRequires(r.s.getDoc("spec", it.ID, 0))` (T1 added `specRequires` to cmd_pm.go). If `len(ids) > 0 && !dry`: build `it.Requires + "," + ids joined by ","`, `req, err := parseRequires(r.s, it.ID, v)`; on `err == nil`: `UPDATE items SET requires=?, updated=? WHERE id=?` (req, now(), id), `r.s.putDoc("spec", rest, it.ID, 0)`, `r.s.event(it.ID, "doc", "requires from spec: "+req, 0)`, `it = r.reload(it)`. On error leave both untouched.
2. Return false if `len(readyProblems(r.s, it)) > 0`, or `r.s.staleCount(it) > 0`, or any task with `Status == "todo"` has no `task` doc.
3. If dry, return true. Else `r.s.setStatus(it, "ready", "readied without planning")`, append `fid(it.ID)+" "+it.Title` to `r.planned` under `r.mu`, `r.log("%s ready without planning (%d tasks)", tag(it), n)`, return true.

## Verify
- Add test `TestReadyWithoutPlanning` in `internal/factory/groom_test.go`:
  - `a := addItem(s, "Base")`; `b := addItem(s, "Next")`; spec for b: `"## Acceptance criteria\n- **AC1**: x\n## Assumptions\n- Requires item <a.ID> merged"`; task `INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'t','AC1','todo')`; `r := newRunner(s, 1)`.
  - Without a packet: `r.readyWithoutPlanning(b, false)` is false, status still backlog, but requires is now `strconv.Itoa(a.ID)` and the spec no longer contains `Requires item`.
  - `s.putDoc("task", "## Goal\nx", b.ID, 1)`: dry call returns true and status stays backlog; non-dry returns true and status is `ready`.
  - `r.readyWithoutPlanning(a, false)` (no spec) is false.
- `factory test internal/factory/groom_test.go`, then `factory gate`.

## Constraints
- Expected size: ~60 changed lines across 2 files.
- Don't call it from the scheduler yet (T3). Don't touch `groomJob`.

## Out of scope
- Dry-run output (T3).
