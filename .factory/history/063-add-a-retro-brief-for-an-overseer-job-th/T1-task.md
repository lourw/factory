## Goal
A brief for the overseer's retro job, built from `retroDigest` plus the current map and lessons.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_retro.go:9-22` (`cmdRetro`): how `since` is taken from `s.docUpdated("map", 0, 0)`
- `internal/factory/cmd_retro.go:63-116` (`retroDigest`)
- `internal/factory/cmd_doc.go:635-679` (`briefGroom`): brief layout to copy (`joinParts`, `section`, `optSection`, Budget line, integration worktree line, Return block)
- `internal/factory/retro_test.go:1-35` (`TestRetroDigest`): test setup to copy

## Do
Add to cmd_retro.go:
```go
// briefRetro is the overseer's retro job: refresh the code map and lessons from what merged
// since the map was saved.
func briefRetro(s *Store) string
```
`joinParts` of:
1. `"# Retro brief: refresh the code map and lessons"`
2. `"Budget: " + budgetFor(s).Reading`
3. `fmt.Sprintf("worktree: %s (branch %s). Read only; change state only with the factory commands below.", integrationWorktree(s), integrationBranch)`
4. `section("What merged since the map was saved", retroDigest(s, s.docUpdated("map", 0, 0)))`
5. `section("Current code map", s.getDoc("map", 0, 0))` (not stripped; you rewrite it)
6. `optSection("Project lessons", stripComments(s.getDoc("lessons", 0, 0)))`
7. `"## Your job\n"` + these rules, one per line:
   - Check the merged items and changed files against the map; read code only where the map may now be wrong.
   - Rewrite only the map sections that changed; keep everything still true, word for word. The map must stay 120 lines or fewer.
   - Add 1-3 lessons only for friction that recurred (the same park reason or finding across items). None is the usual answer.
   - If nothing in the map is out of date and no lesson is warranted, change nothing.
8. `"## Commands\n- map: factory write map <<'EOF'\n  <the whole map>\n  EOF\n- lessons: factory write lessons --append <<'EOF'\n  - <lesson>\n  EOF"`
9. `"## Return (end your reply with exactly)\nDECISION: updated | unchanged\nREASON: <one line: which map sections or lessons changed>"`

## Verify
- Add test `TestBriefRetro` in `internal/factory/retro_test.go`: `s.putDoc("map", "## Packages\n- internal/factory", 0, 0)`, `s.putDoc("lessons", "- keep tests fast", 0, 0)`, one item merged after the map (copy the events INSERT from `TestRetroDigest`). Assert `briefRetro(s)` contains `Retro brief`, `## Merged since`, the item title, `internal/factory`, `keep tests fast`, `120 lines`, `recurred`, `factory write lessons --append`, `DECISION: updated | unchanged`.
- `factory test internal/factory/retro_test.go`, then `factory gate`.

## Constraints
- Expected size: ~45 changed lines across 2 files.
- Don't touch cmd_doc.go, run.go or `retroDigest`.

## Out of scope
- The `factory brief retro` command wiring (T2).
