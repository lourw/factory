Verdict: PASS

## AC check
- AC1: ✅ TestSpecRequires (factory_test.go:587) covers both AC examples ("Requires item 006 (ui.go helpers) merged." → [6], "Requires items 040 and 041 merged" → [40,41]) plus dedupe and no-match rest passthrough; would fail if specRequires regressed.
- AC2: ⚠️ weak test — TestReadyWithoutPlanning (groom_test.go:203) proves the method: requires migrated from spec, spec line removed, false on missing packet, dry leaves backlog, non-dry → ready, no-spec item false. Scheduler wiring ("during factory run… without a groom job") is explicitly deferred to T3 by the packet, and the AC2 event text "ready (readied without planning)" (setStatus run.go:792) is not asserted by any test.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/run.go:773-780`: if parseRequires errors (e.g. spec has "- Requires item 999 merged" but 999 was deleted), the function proceeds and can ready the item with the Requires line still in the spec — the declared dependency is silently dropped. Matches the packet ("On error leave both untouched"), but consider returning false or logging.
- [nit] `internal/factory/groom_test.go:230-235`: no assertion on the status event message; a wrong `why` string in setStatus would pass the test despite AC2 naming the event text.

Notes: `factory test`/`factory gate` could not be executed (shell tool denied in this verifier session); verified statically — all referenced symbols exist (specRequires cmd_pm.go:288, parseRequires store.go:298 handles the leading-comma concat, readyProblems store.go/staleCount stale.go:246 returns 0 for packetless/refless tasks, setStatus store.go:473 emits "ready (readied without planning)"), r.planned append is under r.mu matching groomJob, imports present, and the test traces to pass. Diff is 2 files/~77 lines, groomJob untouched, no scheduler call — matches packet scope.
