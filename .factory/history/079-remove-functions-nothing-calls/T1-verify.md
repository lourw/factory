Verdict: PASS

## AC check
- AC1: ✅ All 11 named symbols gone from their AC1 files (rg -nw over internal cmd); gate PASS (format, lint, test, build). Unused-variant helpers (removeAgentSessionErr, writeRegistryErr, gc) kept and still called; internal/store copies of scanItem/scanner/itemCols/inClause are a different package, actively used, outside AC1 scope; Store.Root removed from internal/store/store.go with zero remaining callers.

## Findings
- none blocking
- [nit] internal/factory/store.go:180 doc comment still reads "// removeAgentSession ..." above removeAgentSessionErr — pre-existing convention (same as removeRunningJobErr at :198), not introduced here.

Notes: commit is pure deletion (6 files, +0/-46, ~45 expected); no tests touched; imports still used in every edited file. Gate cache valid (worktree at verified commit); focused factory test runs pass.
