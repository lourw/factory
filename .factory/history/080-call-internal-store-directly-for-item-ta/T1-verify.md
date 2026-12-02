Verdict: PASS

## AC check
- AC1: ✅ Five wrappers deleted from store.go (diff removes all `func (s *Store) itemErr|itemsErr|itemsWithStatusErr|taskErr|tasksErr` defs). `rg -nw` over internal/factory finds zero references outside the guard strings in layering_test.go:78-82; former callers (cmd_must.go, decision.go, git.go, jobs.go, runner.go, store_err_test.go, etc.) now call s.Item/Items/ItemsWithStatus/Task/Tasks, which promote to the embedded *store.Store methods (internal/store/store.go:259,272,297,436,448) with identical signatures — pure pass-through, no behaviour change. `factory test internal/factory/layering_test.go` PASS; `factory gate --item 80 --task 1` PASS (format, lint, test, build).

## Test quality
- TestNoItemTaskForwarders (layering_test.go:61) is non-tautological: it scans every non-test .go file in the package and errors on any of the five method-definition signatures; reintroducing a wrapper fails the test. Skipping _test.go avoids self-match and matches the packet spec. Caller-side coverage is enforced by compilation (build gate): a leftover `s.itemErr(` call would not build.
- Scope clean: diff touches only internal/factory (14 files, +79/-62); internal/store untouched; other wrappers (resetTasksErr, refreshItemStatusErr, etc.) untouched, as constrained.

## Findings
- [nit] layering_test.go:78-82: guard matches only the exact receiver name `s`; a re-added forwarder with another receiver name (e.g. `func (st *Store) itemErr(`) would slip past. Matches the packet's prescribed strings, so not blocking.
