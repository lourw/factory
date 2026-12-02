Verdict: PASS

## AC check
- AC3: ✅ `TestVerificationBlockRunHint` seeds gate `test_focused` with `{run}` and asserts the block contains `--run <test name>`; then reseeds without `{run}` and asserts `--run` is absent. Non-tautological (fails if the hint is dropped or always shown). `verificationBlock` is the shared producer for both the build brief (cmd_doc.go:443) and verify brief (cmd_doc.go:459). templates/init.md:8 documents `{run}` with the exact requested examples (template file, no test needed).

## Evidence
- `factory test internal/factory/brief_test.go`: PASS test_focused (0s)
- `factory gate`: PASS format, lint, test, build — GATE: PASS
- Diff scope: only cmd_doc.go verificationBlock, templates/init.md bullet, brief_test.go addition (~20 lines). No agent prompt files, no shellRule touched (constraint honored).
- `gate.name` uniqueness confirmed via `ON CONFLICT(name)` (cmd_gate.go:360-361), so the single-row `runHint` assignment in the loop is safe.
- Negative assertion is sound: the remaining block lines (`--item`, logs note) contain no `--run` substring.

## Findings
- none
