## Goal
Planners declare item prerequisites with `requires:` and `--ready` every fully planned item, so whole waves queue at once. Docs only, plus one test assertion.

## Read first (only these; use the line ranges)
- `skills/factory-feature/SKILL.md:25-58`: import example (header lines 29-32) and the **Header** bullet (line 58)
- `skills/factory-feature/SKILL.md:66-72`: Granularity; "Layer it" bullet is line 70, "Tell the user the waves" line 72
- `README.md:26-36`: end-to-end workflow steps (step 4 = skill, step 6 = `factory run`)
- `README.md:41-51`: human command table; `set` row is line 49. The `run` row (line 46) was just rewritten (background-by-default, `--slots 2`, `--foreground`) — leave it untouched.
- `internal/factory/main.go:146`: `set` usage already lists `[--requires 4,6|-]` (and `[--replan]`)
- `internal/factory/cmd_import.go:19-63`: `requires:` header key is parsed (comma-separated item ids)
- `internal/factory/factory_test.go:74-91`: TestSkillPlansWithImport

## Do
- SKILL.md import example: add a header line `requires: 12` after `prio: 2`.
- SKILL.md **Header** bullet: add `requires` (optional, comma-separated ids of items that must merge first; omit when none).
- SKILL.md "Layer it": rewrite as: foundation items (new package or helper) first; each consumer gets its own item and declares its prerequisites with `requires: <ids>` in the import header (or `factory set <id> --requires 4,6` for an existing item); `--ready` every fully planned item; `factory run` starts each one once its requirements merge, including later in the same run. Remove the "import the rest without `--ready`" / "Requires item NNN merged" / "Ready them once that item merges" text.
- SKILL.md line 72: keep "Tell the user the waves", phrased as which items start now and which wait on which `requires`.
- README: in step 4 or 6 add one or two sentences: items can declare `requires:` (import header, or `factory set <id> --requires 4,6`); `factory run` holds such an item until its requirements merge and starts it within the same run. Update the `set` row in the command table to include `[--requires 4,6|-]` and say what it does (`-` clears).
- Extend TestSkillPlansWithImport: add `"requires:"` to the `want` list, and fail if SKILL.md contains `"without `--ready`"`.

## Verify
- `go test ./internal/factory/ -run TestSkillPlansWithImport`
- `gofmt -l .` empty

## Constraints
- ~30 lines across 3 files: `skills/factory-feature/SKILL.md`, `README.md`, `internal/factory/factory_test.go`.
- Keep the existing strings the test already checks (`factory import - --ready`, `=== spec`, `=== T1:`, `factory cat plan`, `**claude**: may be lighter`).

## Out of scope
- Any Go code outside the test; agents/, commands/, templates/.
- The `run` row of the README command table (recently rewritten for background-by-default).
