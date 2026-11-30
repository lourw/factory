Verdict: PASS

## AC check
- AC1: ✅ TestStageHistoryUnderIgnoredFactoryDir passes (focused `factory test` PASS; full gate PASS). Non-tautological: it asserts concrete paths from `git diff --cached --name-only` and differs from the passing control TestStageHistory only by the tracked `.gitignore` containing `.factory/`. Without `-f`, git skips the ignored parent directory (gitignore(5): a file cannot be re-included when its parent dir is excluded, "no matter where" the re-include is defined — so ensureExclude's `!.factory/history/` in info/exclude is inert), nothing stages, and the `contains` check fatals. Note: pre-fix failure could not be re-executed here (sandbox denies out-of-worktree writes and `git check-ignore`); confirmed by the control-test delta and git semantics, matching the real bug (repo's own .gitignore:2 is `.factory/`).
- AC2: ✅ run.go:1261 uses `gitRun(fw, "add", "-f", "--", ".factory/history")` with the required one-line comment; new test proves history item.json + _project/gate.json stage under an ignoring `.gitignore`.

## Findings
- [nit] `internal/factory/history_stage_test.go:63-65`: errors from `os.WriteFile` (.gitignore, a.txt) and `git add -A` are ignored. If the .gitignore write silently failed, the test would degrade into a duplicate of the control test and still pass. Matches existing TestStageHistory style, so non-blocking.

Scope: 2 files, +38/-1 (≈ packet's ~35); ensureExclude, cmdInit, root .gitignore untouched; no T2 init-warning creep; no debug code.
