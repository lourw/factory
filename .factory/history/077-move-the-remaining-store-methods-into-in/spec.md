## Problem
Store methods and raw `s.db` queries are still spread across internal/factory after internal/store exists: agent-run, session and running-job bookkeeping and the requires helpers in store.go, gate runs and the gate cache in cmd_gate.go (`recordRun`, `cachedPass`, `envFor`'s query, stats queries), packet-ref rows in stale.go, history and tag queries, and `gateRows` in cmd_doc.go. Several of these still exit the process through cmd_must.go wrappers when the runner calls them (`runGate` → `recordRun`). This slice moves the row access into internal/store with error results, so the runner's gate and bookkeeping paths log store errors instead of exiting, and factory's store.go shrinks to the embedding wrapper.

## Acceptance criteria
- **AC1**: agent-run, agent-session, running-job and gate-run rows (including the gate cache lookup) are read and written only through internal/store methods that return errors; `runGate` returns a store error to its caller instead of exiting (test with a closed database)
- **AC2**: packet-ref rows (`storeRefs`/`refs` storage) and `gateRows` live in internal/store; classification of refs (git diffs) stays in internal/factory
- **AC3**: no file in internal/factory other than store.go references `s.db` (`TestOnlyStoreGoTouchesDB` in `internal/factory/layering_test.go`)

## Out of scope
- Replacing the exiting wrappers in cmd_must.go with direct `store.` calls in commands.
- Replacing the gitx delegates with direct calls.

## Assumptions
- Requires "Create internal/store with the schema, migrations and item, task and doc methods" merged.
- Quick-mode item: the overseer writes the packets when its turn comes.
