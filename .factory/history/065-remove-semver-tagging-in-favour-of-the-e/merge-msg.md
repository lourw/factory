Delete semver tag creation, re-pointing, and pushing entirely: tags.go and
its call sites in squash-merge, the factory rebase, and land are gone, and
the `tagging` config key is removed (guard test keeps it out).
`factory land --push` now pushes main without --follow-tags. Version info
already comes from the embedded build version, so the tagging machinery was
redundant; README, help text, and e2e scripts no longer mention it.
