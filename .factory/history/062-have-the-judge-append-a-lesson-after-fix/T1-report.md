Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: `briefJudge` now tracks `friction` in the task loop (set when `t.Fixes > 0` or any trimmed verify-doc line starts with `- [blocking]`), builds a `Lessons` section (current lessons doc via `stripComments`, `(none yet)` when empty, plus the append-one-line instruction) only when friction is found, and inserts it into `joinParts` right after the Diffstat section. Commands/Return text untouched.
- `internal/factory/brief_test.go`: added `TestBriefJudgeLessons`.
## Tests
- `TestBriefJudgeLessons` in `internal/factory/brief_test.go`: proves the judge brief omits the lessons instruction with no fix rounds/blocking findings, includes it plus the lessons content when `fixes=1`, and includes it again on a `- [blocking]` verify line with fixes back to 0. Failed before the change, passes after.
## Follow-ups
- None; teaching other jobs to write lessons remains out of scope per packet.
