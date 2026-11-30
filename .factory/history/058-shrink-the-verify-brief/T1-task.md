## Goal
`diffSection` prints a hunk whose +/- lines also appear in later files once, with `# same change in: b, c` after it, and drops the duplicates.

## Read first (only these; use the line ranges)
- `internal/factory/inline.go:216-258`: diffSection (chunks are per-file, each starts with "diff --git ")
- `internal/factory/inline_test.go:193-222`: TestDiffSection (repo setup and asserts to copy)

## Do
1. Add `func collapseHunks(chunks []string) []string` in inline.go. It returns a slice the same length as chunks (so the numstat index `i` in diffSection stays aligned); a dropped file becomes "".
   - For each chunk: `path` = last field of its first line, minus "b/". Split at the first "\n@@ ": header = before it; hunks = the rest split on "\n@@ " (re-prefix "@@ " to every hunk after the first). No hunks (binary, rename) → keep the chunk as is.
   - Hunk key = its lines after the first (the @@ line) that start with "+" or "-", joined by "\n". Empty key → keep.
   - Keep `first := map[string][2]int{}` (key → chunk, hunk index) and `also := map[[2]int][]string{}`. If a key was seen in an earlier, different chunk: append path to `also[first[key]]` and drop the hunk. Otherwise record it and keep it.
   - Rebuild each chunk: header + kept hunks joined by "\n"; after a hunk with `also` entries append the line `# same change in: ` + strings.Join(paths, ", "). A chunk left with no hunks becomes "". Do the rebuild after scanning all chunks (the also lists are filled by later files).
2. In diffSection call `chunks = collapseHunks(chunks)` before the budget loop, and `continue` on "" chunks in the loop.

## Verify
- Add test `TestDiffSectionCollapsesSameHunks` in `internal/factory/inline_test.go`: temp repo (copy TestDiffSection setup); commit a.sh, b.sh, c.sh each `#!/bin/sh\necho one\necho two\n`; then change `echo two` to `echo three` in all three, and in c.sh also append `echo extra`; commit; `sha` = HEAD. Assert `diffSection(dir, sha, 400)`:
  - `strings.Count(out, "+echo three") == 1`;
  - contains `# same change in: b.sh, c.sh`;
  - contains `+echo extra` and `diff --git a/c.sh b/c.sh` (c.sh keeps its unique hunk);
  - doesn't contain `diff --git a/b.sh` (b.sh fully collapsed).
  Note: with default context, c.sh's two edits may be one hunk; if so, put `echo extra` after ~8 filler lines in all three files' original content so the hunks are separate.
- TestDiffSection must still pass unchanged.
- `factory test internal/factory/inline_test.go` must pass, then the full gate.

## Constraints
- ~80 changed lines across inline.go and inline_test.go. If it's much bigger, stop and report.
- Don't touch codeSection or cmd_doc.go.

## Out of scope
- Same-file duplicates, fuzzy matching
