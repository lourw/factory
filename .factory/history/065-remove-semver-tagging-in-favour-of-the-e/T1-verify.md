Verdict: PASS

## AC check
- AC1: ✅ tags.go (-127) and tags_test.go (-27) deleted (glob finds no tags*.go). `tagging` gone from configKeys (store.go:285-300), so cmd_human.go:555 rejects `factory internal config tagging semver` as unknown key; the old value-validation block is deleted. squash-merge block gone from mergeJob (run.go, was ~1473), both syncTags calls + method gone from syncFactory (setFactoryConflict/giveUpRebase kept), landFactory's syncTags block gone (git.go ~356). `rg -i "tagging|tagCommit|syncTags|baseVersion|nextVersion|semver"` over internal/, cmd/, assets.go returns only TestTaggingKeyRemoved itself and version_test.go:23 (047 BuildInfo case, unrelated). TestTaggingKeyRemoved (factory_test.go:1062) passes and would fail if the key were re-added (not tautological). factory gate: PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/factory_test.go:1062`: TestTaggingKeyRemoved only checks the map; no end-to-end test that the CLI actually dies on the key. The die path (cmd_human.go:555) is a single lookup on that same map, so the proof holds; an exec-level test would be belt-and-braces.
- Constraints honored: factory_tags CREATE TABLE (store.go:34) untouched, land push untouched (T2), history tests migrated to post_land exactly as the packet specified; scope is deletions + the prescribed test edits only.
