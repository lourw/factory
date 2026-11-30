## Goal
Remove the tagging code path completely, keeping the gate green.

## Read first (only these; use the line ranges)
- `internal/factory/tags.go` (whole file, 127 lines: delete) and `internal/factory/tags_test.go` (delete)
- `internal/factory/run.go:1331-1373`: `syncFactory` calls `r.syncTags(fw)` at 1349 and 1371; method `(r *runner) syncTags` at 1397-1402 (delete the method and both calls; keep the neighbouring `setFactoryConflict`/`giveUpRebase` code)
- `internal/factory/run.go:1473-1479`: the `if r.s.cfg("tagging", ...) { tagCommit(...) }` block after the squash commit (delete)
- `internal/factory/git.go:357-359`: cmdLand's `if s.cfg("tagging", "off") == "semver" { syncTags(s, s.root, logf) }` (delete)
- `internal/factory/store.go:285-290`: `configKeys` map, `"tagging"` entry at 288 (delete)
- `internal/factory/cmd_human.go:558-560`: tagging value validation in cmdConfig (delete)
- `internal/factory/main.go:172`: `config` usage lists `tagging` (drop the word)
- `internal/factory/history_project_test.go:11-119`: uses `tagging` as a sample config key at 15, 49-51, 71, 77, 102-104 (switch to `post_land` with value `echo hi`, keeping the test's intent; `post_land` is an existing config key)

## Do
1. Delete the two files and the blocks above. Remove imports that become unused (run `factory gate`; `go vet` flags them).
2. `rg -n -i "tagging|tagCommit|syncTags|baseVersion|nextVersion|semver" internal/` must return only unrelated hits (047's version.go may mention a tagged module version; leave it).

## Verify
- Add `TestTaggingKeyRemoved` in `internal/factory/factory_test.go`: `_, ok := configKeys["tagging"]` is false.
- `factory gate`.

## Constraints
- Deletions plus a few test edits. Don't touch the `factory_tags` CREATE TABLE line (store.go:34) or the land push (T2).
