Verdict: PASS

## AC check
- AC1: ✅ SKILL.md:33 adds `requires: 12` after `prio: 2`; SKILL.md:71 "Layer it" now says to declare prerequisites with `requires:` and `--ready` every fully planned item with `factory run` starting each once requirements merge; old "import the rest without `--ready`" / "Requires item NNN merged" / "Ready them once that item merges" text is gone (rg: no matches). TestSkillPlansWithImport passes and its new negative assertion (`without \`--ready\``) fails if the old guidance returns.
- AC2: ✅ README:33 (step 6) documents `requires:` via import header or `factory set <id> --requires 4,6` and that the run holds the item until requirements merge, starting it in the same run; README:49 `set` row adds `[--requires 4,6|-]` and explains `-` clears.

## Evidence
- `factory test TestSkillPlansWithImport`: PASS.
- `factory gate --item 40 --task 1`: PASS (format/lint/test/build; format covers gofmt).
- Doc claims match the CLI: `set` usage lists `[--requires 4,6|-]` (main.go:146); `requires:` header key parsed (cmd_import.go:60-61).
- Constraints held: README `run` row untouched (context-only in diff); all five preserved strings still asserted and passing; changes confined to the 3 packet files (~10 lines); no Go code outside the test.

## Findings
- [nit] `internal/factory/factory_test.go:83`: the added `"requires:"` want-string is not specific to the import example — it also matches `` `requires: <ids>` `` in the "Layer it" bullet, so deleting only the `requires: 12` header line would not fail the test. The packet prescribed exactly this assertion, and the key regression (old guidance returning) is covered by the negative assertion, so not blocking. Stronger alternative: assert `"prio: 2\nrequires: 12"`.

No blocking findings: docs-only change, verified content matches packet and CLI reality, tests and gate green.
