Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/tags.go`, `internal/factory/tags_test.go`: deleted (whole tagging implementation)
- `internal/factory/run.go`: removed both `r.syncTags(fw)` calls in `syncFactory`, the `(r *runner) syncTags` method, and the `tagging`/`tagCommit` block after the squash commit
- `internal/factory/git.go`: removed cmdLand's `tagging`/`syncTags` block
- `internal/factory/store.go`: removed `"tagging"` from `configKeys` (so `factory internal config tagging ...` dies as unknown key); `factory_tags` CREATE TABLE line untouched
- `internal/factory/cmd_human.go`: removed the tagging value validation in cmdConfig
- `internal/factory/main.go`: dropped `tagging` from the `config` usage string
- `internal/factory/history_project_test.go`: switched the sample config key from `tagging`/`semver` to `post_land`/`echo hi` in both tests, keeping intent
## Tests
- `TestTaggingKeyRemoved` in `internal/factory/factory_test.go`: proves `configKeys` no longer has `tagging` (failed before the change, passes after)
- `factory gate`: format, lint, test, build all green
- `rg -n -i "tagging|tagCommit|syncTags|baseVersion|nextVersion|semver" internal/` returns only the new removal test
## Follow-ups
- None; land push left for T2 as instructed
