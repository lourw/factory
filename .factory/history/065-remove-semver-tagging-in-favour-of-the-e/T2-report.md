Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/git.go`: cmdLand push is now `gitRun(s.root, "push", remote, mb)` — dropped `--follow-tags`.
- `README.md`: deleted the `tagging` config bullet and the "with `--follow-tags`" clause from the `remote` bullet.
- `test/e2e/tags.sh`: deleted (staged via `git rm`; nothing referenced it — the Go checks use `test/e2e/*.sh` globs).
- `test/e2e/phase3.sh`: header line no longer says "tagging".
## Tests
- `TestE2EScriptsExitOnFailure` in `internal/factory/factory_test.go`: PASS via `factory test TestE2EScriptsExitOnFailure` — the e2e script glob checks still pass with tags.sh gone.
- `factory gate --item 65 --task 2`: PASS on format, lint, test, build.
- `rg -n -i "follow-tags|tagging"`: no matches in docs, scripts, or non-test Go code.
## Follow-ups
- `rg -n -i "follow-tags|tagging" .` still matches `TestTaggingKeyRemoved` in `internal/factory/factory_test.go` (added by T1 at 9d53bf4). That guard test legitimately references the string to prove the config key is gone; the brief's "returns nothing" criterion can't be met without deleting a test, and the packet's constraints forbid touching Go code beyond the flag. Left as-is — if the criterion is meant literally, a follow-up should rename the test and key lookup.
