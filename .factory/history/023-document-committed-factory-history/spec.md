## Problem
README and the package doc still say only code gets committed. They need to explain what `.factory/history/` holds, when it is written, how a fresh clone rebuilds, and what stays local.
## Acceptance criteria
- **AC1**: README has a "History in git" section covering: contents (per-item spec/packets/reports/usage/events, project map/lessons/gate/config), written into each squash commit, rebuilt by `factory init`, backfill with `factory internal history export`, and what stays local (DB, logs, cache, gate env, machine paths)
- **AC2**: the package doc in `internal/factory/main.go` no longer claims only code is committed, and a test asserts README mentions `.factory/history`
## Out of scope
- Code changes.
