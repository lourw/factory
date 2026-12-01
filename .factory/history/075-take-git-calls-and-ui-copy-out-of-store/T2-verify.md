Verdict: PASS

## AC check
- AC2: ✅ rerun_test.go unchanged (not in diff stat) and passes; it calls s.markRerun (rerun_test.go:40), which now routes through rerunPlan (git.go:173) + resetTasksErr (store.go:631). Diffed moved code against deleted markRerunErr line-by-line: tn lookup, featureWorktree/dirExists gate, selection switch, and rev-parse are verbatim; resetTasksErr keeps the same UPDATE SQL, rerun: event, and judging→building, writing only rows. Error semantics preserved (tasksErr + check in the wrapper, cmd_must.go:139-144). Note: signature is rerunPlan(s, it, n, ts) — the extra ts param is exactly what packet step 1 mandates; AC prose is a summary.
- AC3: ✅ TestStoreGoHasNoGitOrUI (layering_test.go:24) reads store.go and t.Errorf's on each of all 9 forbidden substrings via strings.Contains — non-tautological (injecting e.g. `gitOut(` into store.go trips it). rg confirms store.go contains none of them; gitOut/findRoot/needsYouErr moved to git.go, gitx import dropped from store.go.

## Tests run
- factory test ./internal/factory/... → PASS (ok factory/internal/factory; go cache keys on source, so the pass is against this tree)
- factory gate --item 75 --task 2 → PASS (format, lint, test, build)

## Findings
- [nit] Brief's Verify section says `factory test internal/factory`, which resolves to `go test ./internal` and fails "no Go files"; use `./internal/factory/...`. Packet wording, not a commit defect.

## Notes
- Scope: 4 files, +86/−64, within the ~100-line budget; don't-touch list respected (cmd_doc.go, needsYouErr call sites, nextStep untouched).
- Old code wrote rerun_from whenever rev-parse succeeded; new skips when from=="". Unreachable difference (rev-parse on success always prints a hash); not a finding.
