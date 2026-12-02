Verdict: PASS

## AC check
- AC2: ✅ `rg -nw` over internal/factory finds zero definitions of the seven forwarders (only string literals inside the guard test). store.go diff removes all seven (-35 lines). Callers in agent.go, cmd_must.go, recover.go, runstatus.go, store_err_test.go now call the embedded store's PascalCase methods, which exist in internal/store/runs.go:19-90 with matching signatures (`runningJob = store.RunningJob` alias keeps return types compatible). Guard test TestNoJobForwarders (layering_test.go:95-123) scans all non-test .go files and errors if any of the seven is re-defined as a method — it would fail on reintroduction, not tautological. `factory test internal/factory/layering_test.go` PASS; `factory gate --item 80 --task 2` PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/layering_test.go:110-116`: guard matches only the exact receiver form `func (s *Store) `; a re-added wrapper with a different receiver name (e.g. `func (st *Store)`) or defined on a test file would evade it. Same limitation as T1's TestNoItemTaskForwarders, so consistent with the established pattern — not blocking.

Constraints honored: recordAgentRunErr untouched (store.go:159); diff touches only packet-listed files; store_err_test.go changes are pure call-site renames with assertions preserved; no leftover debug code.
