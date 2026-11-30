Verdict: PASS

## AC check
- AC1: ✅  TestBriefRetro asserts all AC content: `Retro brief`, digest via `## Merged since` + merged item title (part 4, since `s.docUpdated("map",0,0)`), current map body `internal/factory` (part 5, not stripped; digest only shows the map's line count, so this proves the map section), lessons `keep tests fast` (part 6), rules `120 lines`/`recurred` (part 7), `factory write lessons --append` (part 8), `DECISION: updated | unchanged` (part 9). Dropping any part fails the test — not tautological. CLI wiring (`factory brief retro` dispatch) is explicitly T2/out of scope; briefRetro is unused until then, which compiles and lints clean.

## Evidence
- `factory test internal/factory/retro_test.go`: PASS (log shows `ok factory/internal/factory`; package-level cache keyed to test sources).
- `factory gate --item 63 --task 1`: PASS format/lint/test/build.
- `git show --stat`: 40 insertions, 2 files (cmd_retro.go, retro_test.go) — within ~45-line budget; cmd_doc.go/run.go/retroDigest untouched.
- Layout matches briefGroom idiom (joinParts/section/optSection/Budget/worktree line/Return block); helpers all exist (cmd_doc.go:294-322, budget.go:16, git.go:18,49).
- No leftover debug code; error paths (git failure) already handled inside retroDigest.

## Findings
- none blocking.
- [nit] cmd_retro.go:31 — the outer `## What merged since the map was saved` heading wraps a digest that itself emits `## Merged since` headings (same level, redundant). Packet-specified verbatim, so not a deviation; consider demoting one level if it reads badly in T2.
