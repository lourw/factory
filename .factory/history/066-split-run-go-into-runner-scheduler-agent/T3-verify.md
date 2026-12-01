Verdict: PASS

## AC check
- AC1: ✅ run.go is gone (ls: no such file). Reconstructed each packet range from the pre-move run.go (git show c0e6919^:internal/factory/run.go) and `git diff --no-index` against the four new files: only differences are package/import headers and separator blank lines — zero content changes, and the ranges (22-88, 90-108, 110-142, 144-333, 335-691, 693-822, 824-831, 833-960) cover every non-blank line, so no declaration was lost or retyped. `factory gate` (format/lint/test/build) PASS; TestRunnerFilesStaySmall and TestNoParkInRunner pass. Only existing-test edit is the authorized run_test.go:67 "run.go"→"scheduler.go" (commit stat: run_test.go 2 +-).
- AC2: ✅ layout_test.go reads all seven files with os.ReadFile, t.Errorf on missing file, bytes.Count newline > 400 → t.Errorf, and t.Errorf if run.go still exists. Not tautological: fails on missing file, >400 lines, or run.go restored (current max is scheduler.go at 369).

## Findings
- [nit] `internal/factory/inline.go:109` and `internal/factory/inline_test.go:179`: doc comment and test-fixture string still cite "`run.go:260-292`" as the packet-line example; the file no longer exists. Harmless (string data, never read from disk) and arguably out of packet scope ("don't touch non-run files"); a future packet could refresh the example to scheduler.go.

Notes (not findings): `factory test internal/factory` fails with a harness setup error ("no Go files in .../internal"); `factory test internal/factory/...` and named-test invocations pass — invocation quirk, not a code issue. agent.go/jobs.go/merge.go untouched; commit touches exactly the seven packet files; scheduler.go at 369 lines so the markRefreshed/wasRefreshed overflow contingency was correctly not triggered.
