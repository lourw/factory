Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_pm.go`: added `requiresLineRe` (matches `(?i)^\s*-\s*requires items?\s+(...)`) plus a small `requiresNumsRe` (`\d+`), and `specRequires(spec string) (ids []int, rest string)` just above `readyProblems`. It splits the spec on `\n`, collects every number in the matched group via `strconv.Atoi` (`006` → 6), drops those lines, joins the kept lines with `\n`, dedupes ids keeping first-seen order, and returns `nil, spec` untouched when no line matched. `regexp`/`strconv` were already imported.
- `internal/factory/factory_test.go`: added `TestSpecRequires` (table-driven) after `TestParseRefs`.
## Tests
- `TestSpecRequires` in `internal/factory/factory_test.go`: proves `- Requires item 006 (ui.go: styled, st) merged.` yields `[6]` with the line removed from the spec, `- Requires items 040 and 041 merged` yields `[40 41]` and an empty rest, repeated ids across lines (`7, 9` then `7`) dedupe to `[7 9]`, and a non-list line (`No Requires item here`) returns `nil` with the spec byte-for-byte unchanged. Written first and confirmed failing (build failure: undefined `specRequires`) before implementing.
- `factory test internal/factory/factory_test.go`: PASS. `factory gate --item 60 --task 1`: PASS on all four checks.
## Follow-ups
- Out of scope, not done: nothing calls `specRequires` yet — wiring it into ready/T2 (writing requires and the cleaned spec) is the next task; the helper is intentionally pure and does not touch the store.
- Decisions the packet didn't dictate: ids are not validated against existing items here (`parseRequires` does that when T2 writes them, and it would reject self-references); a digit run that overflows `int` is skipped rather than erroring; kept lines are rejoined with `\n` so a spec whose only change is a dropped trailing line loses that line, which is the intended "spec without those lines".
- Used `reflect.DeepEqual` in the test (`reflect` is already imported; `fmt` is not), so an all-dropped spec compares as `""` and a no-match spec as `nil` ids.
