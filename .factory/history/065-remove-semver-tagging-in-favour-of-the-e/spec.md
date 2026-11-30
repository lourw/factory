## Problem
`tagging semver` creates annotated vX.Y.Z tags on factory squash commits, re-points them after rebases and lands, and pushes them with `--follow-tags`. It's off by default, unused in this repo (no tags exist), and adds ~200 lines plus an e2e script. Go already stamps the git revision into the binary (`factory version`, item 047), which answers "which build is this", so the feature isn't worth keeping.

## Acceptance criteria
- **AC1**: no tags are created or moved anywhere: tags.go and tags_test.go are gone, `tagging` is no longer a config key (`factory internal config tagging semver` is rejected as an unknown key), and squash-merge, the factory rebase and `factory land` have no tagging code
- **AC2**: `factory land --push` pushes main without `--follow-tags`, and the README, help text and e2e scripts no longer mention tagging

## Out of scope
- Dropping the `factory_tags` table (harmless; item 056's numbered migrations can drop it later).
- Changing how `factory version` (047) renders a tagged module version.

## Assumptions
- Projects with `tagging` still in their config rows keep the row; it's simply ignored (unknown keys already are, see the `bogus` key in history_project_test.go).
