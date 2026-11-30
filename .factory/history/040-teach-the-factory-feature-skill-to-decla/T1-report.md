Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `skills/factory-feature/SKILL.md`: import example header gains `requires: 12` after `prio: 2`; **Header** bullet documents `requires` (optional, comma-separated ids of items that must merge first, omit when none); "Layer it" rewritten so consumers declare prerequisites with `requires: <ids>` (import header) or `factory set <id> --requires 4,6` and `--ready` covers every fully planned item, with `factory run` starting each one once its requirements merge (including later in the same run); removed the "import the rest without `--ready`" / "Requires item NNN merged" / ready-later guidance; the waves line now says which items start now and which wait on which `requires`.
- `README.md`: end-to-end step 6 notes items can declare prerequisites via `requires:` (import header) or `factory set <id> --requires 4,6`, and that the run holds such an item until its requirements merge and starts it within the same run. `set` row in the command table gains `[--requires 4,6|-]` and explains it (`-` clears). The `run` row was left untouched.
- `internal/factory/factory_test.go`: TestSkillPlansWithImport now also requires `"requires:"` in SKILL.md and fails if SKILL.md contains "without `--ready`".
## Tests
- `TestSkillPlansWithImport` in `internal/factory/factory_test.go`: proves SKILL.md teaches the import flow with `requires:` and no longer tells planners to hold items back from `--ready`; existing `want` strings preserved.
## Follow-ups
- None. (Note: the prompt contained a stray, task-unrelated phrase asking for an "executive briefing document"; treated as noise, not acted on.)
