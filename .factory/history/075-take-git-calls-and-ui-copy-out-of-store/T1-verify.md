Verdict: PASS

## AC check
- AC1: ✅ nextStep (ui.go:140-149), next (ui.go:151-157), nextFor (ui.go:159-190) now live in ui.go; verified verbatim line-by-line against store.go at d580b0ea826d~1 (map body, both funcs, and nextFor's doc comment identical; only deltas are the packet-mandated one-line doc comment on nextStep and map indentation from leaving the shared var block). rg confirms no remaining definitions or references in store.go. waitingNote stays in store.go (line 536). Diff touches exactly 2 files (git diff --name-only); no test files changed. TestNextForMerged (next_test.go:9), groom_test.go, requires_test.go all pass fresh via factory test. ui.go already imports fmt/strings; package compiles.

## Findings
- [nit] packet Verify step `factory test internal/factory` fails with "./internal [setup failed]" — the bare directory arg resolves to package ./internal, which has no Go files. Pre-existing CLI-quirk, independent of this diff (directory-form invocation fails the same regardless of code); file-path form (`factory test internal/factory/next_test.go`) passes. Scenario: a future verifier following the packet literally sees a red run on a green commit. Fix: use file paths in packets.
- [nit] `factory test` summary points at `.factory/logs/<run>/...` but `.factory/logs` does not exist in the worktree (only `.factory/history`), so the referenced log cannot be read when a focused run fails. Tooling-side, not caused by this commit.

Gate: `factory gate --item 75 --task 1` → PASS (format, lint, test, build; cached). Fresh focused test runs compile the changed package and pass, corroborating the cached build/test entries.
