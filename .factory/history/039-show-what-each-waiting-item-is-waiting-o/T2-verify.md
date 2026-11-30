Verdict: PASS

## AC check
- AC3: ✅ TestSummaryWaiting (requires_test.go:99) seeds B ready with requires=001, captures r.summary() via r.logFile, and asserts "waiting (1):", "  002 B: waits on 001", and that the waiting line's index is before "remaining:". Removing the block, miscounting N, mangling the item-line format, or moving the block after the counts/remaining section each fail the test. Focused run passes; `factory gate --item 39 --task 2` passes (format, lint, test, build).

## Findings
- [nit] `internal/factory/run.go:1187-1195`: waitingNote(r.s, it) is called twice per item (filter loop and print loop), each doing DB queries. Recompute cost is trivial at summary time; could collect the note alongside the item.

Notes (non-blocking):
- Packet said newRunner takes two args; actual signature is (s, slots, features) — the test correctly calls newRunner(s, 1, 1), matching TestActivateSkipsUnmetRequires. Stale packet text, not a code defect.
- "Nothing waiting prints nothing new" holds via the `len(waiting) > 0` guard (run.go:1192); no other summary lines touched (diff is +42/-0 across exactly the 2 packet files).
