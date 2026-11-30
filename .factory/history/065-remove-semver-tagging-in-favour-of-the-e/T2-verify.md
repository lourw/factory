Verdict: PASS

## AC check
- AC2: ✅ `git.go:406` is now `gitRun(s.root, "push", remote, mb)` (no `--follow-tags`); README:149 remote bullet dropped "with `--follow-tags`" and the `tagging` bullet is gone; land help text (`main.go:146`) and the `remote` config description (`store.go:289`) contain no tag mentions; `test/e2e/tags.sh` deleted and `phase3.sh:2` no longer says "tagging". `rg -n -i tag test/e2e` returns zero matches, and repo-wide `rg -n -i "follow-tags|tagging"` only hits `TestTaggingKeyRemoved` (a T1 guard test asserting the config key is absent — an absence-assertion, not a product mention). Gate PASS (format/lint/test/build); `factory test TestE2EScriptsExitOnFailure` passes fresh against the post-deletion `test/e2e/*.sh` glob; no file references `tags.sh`.

## Findings
- [nit] `internal/factory/git.go:406`: no test would fail if `--follow-tags` were reintroduced — the only former coverage was the deleted tags.sh, and no test asserts the push argv. Packet scoped ~30 lines with no test additions and forbade touching Go beyond the flag, so acceptable; a future e2e asserting the remote receives main and zero tags would close the gap.
- [nit] `internal/factory/store.go:34`: dead `factory_tags` table remains in the schema (unused anywhere under internal/). Pre-existing at packet tip d8ef28d and a T1 leftover; T2's constraint barred Go changes beyond the flag, so correctly untouched here.

Diff matches the packet exactly (4 files, ~30 lines + deleted script). No scope creep, no leftover debug code.
