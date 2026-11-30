Verdict: PASS

## AC check
- AC1: ✅ `TestVersionOf` covers every branch of `versionOf` (tag passthrough, 12-char revision, `+dirty` on `vcs.modified=true`, pseudo-version rejection, nil → `unknown`); each branch fails if broken. `TestFileVersionTestBinary` proves `fileVersion` reads build info from a real binary. `run.go:180` emits `run: version <v> slots=%d main=%s` via `selfVersion()`; old string `run: slots` exists nowhere else (only `dry run: slots=` at run.go:571, correctly left alone; no test/e2e references). Focused tests PASS; `factory gate --item 47 --task 1` PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/run.go:180`: no test asserts the new `run: version` log line — a silent revert to `run: slots=` would not fail any test. Packet's Verify section did not require one; not blocking.

Notes: pseudo-version regex is prefix-anchored (no `$`), so `+incompatible` and v2+ pseudo-versions are still rejected; `len(rev) > 12` guard handles short revisions; scope clean (64 lines, stdlib only, no T2 reload logic, `version` in human group).
