Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_retro.go`: added `briefRetro(s *Store) string` — joinParts brief with title, Budget line, read-only integration worktree line, the retro digest under "What merged since the map was saved" (since `s.docUpdated("map", 0, 0)`), the unstripped current map, optSection lessons, the four rewrite rules (only changed sections, ≤120 lines, 1-3 lessons only for recurring friction, change nothing if nothing is stale), the map/lessons write commands, and the `DECISION: updated | unchanged` return block.
- `internal/factory/retro_test.go`: added `TestBriefRetro`.
## Tests
- `TestBriefRetro` in `internal/factory/retro_test.go`: with a map, a lesson and one item merged after the map, asserts the brief contains `Retro brief`, `## Merged since`, the item title, the map body, the lesson, `120 lines`, `recurred`, `factory write lessons --append` and `DECISION: updated | unchanged`. Written first; failed (undefined: briefRetro), then passed.
## Follow-ups
- Command wiring for `factory brief retro` is T2 (out of scope here).
- Note for the map/lessons: gofmt requires a space before a trailing `+` in multi-line string concatenation; the packet's inline example used `"\n"+` and cost one gate attempt.
