## Goal
`briefJudge` adds a "Lessons" section, only when some task needed fix rounds or had a blocking finding.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:522-556` (`briefJudge`): the task loop (528-540) and `joinParts` list (541-555)
- `internal/factory/cmd_retro.go:109-118` (`retroDigest`): how fix rounds and `- [blocking]` verify lines are detected
- `internal/factory/cmd_doc.go:294-308` (`section`, `optSection`)
- `internal/factory/brief_test.go:78-88` (`TestBriefGroom`): brief test pattern

## Do
1. In the existing task loop of `briefJudge` (528-540), set `friction := true` when `t.Fixes > 0` or any trimmed line of `s.getDoc("verify", it.ID, t.N)` starts with `- [blocking]`.
2. Build `lessons := ""`; if `friction`:
   ```go
   lessons = section("Lessons", orNone(stripComments(s.getDoc("lessons", 0, 0)))+"\n\n"+
       "Some tasks needed fix rounds. If the findings show a project convention a future builder would trip on again "+
       "(not a one-off slip, not already listed above), append ONE line:\n"+
       "  factory write lessons --append <<'EOF'\n  - <convention, imperative, one line>\n  EOF\nOtherwise add nothing.")
   ```
   There is no `orNone` helper (only `orDash`, which yields "-"): inline it — use `"(none yet)"` when the lessons doc is empty.
3. Insert `lessons` into the `joinParts` list right after `optSection("Diffstat vs factory", stat)` (line 547; joinParts drops empty strings).
4. Don't change the Commands or Return text (it now ends in `merge | tasks-added | needs-human` — leave as is).

## Verify
- Add test `TestBriefJudgeLessons` in `internal/factory/brief_test.go`: `s.putDoc("spec", "## Acceptance criteria\n- **AC1**: x", id, 0)`; task `INSERT INTO tasks(item_id,n,title,covers,status) VALUES(?,1,'t','AC1','verified')`; `s.putDoc("lessons", "- use t.TempDir", 0, 0)`.
  - `briefJudge(s, it)` does NOT contain `write lessons --append`.
  - `UPDATE tasks SET fixes=1`: brief contains `write lessons --append` and `use t.TempDir`.
  - fixes back to 0, `s.putDoc("verify", "- [blocking] boom", id, 1)`: brief contains `write lessons --append`.
  - `gitRun` failing outside a repo is fine: the diffstat section is just dropped.
- `factory test internal/factory/brief_test.go`, then `factory gate`.

## Constraints
- Expected size: ~30 changed lines across 2 files.
- Don't touch run.go, `judgeJob`, `briefRescope`, or the other briefs.

## Out of scope
- Teaching other jobs (builder, verifier) to write lessons.
