Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: in `briefGroom`'s return section, replaced the old needs-human guidance with the decide-and-record rule: pick the least surprising option, record it in the spec's Assumptions as `- DECIDED: <choice> (<why>)` via `factory write spec`, return ready; needs-human only when every option is costly to reverse (stored data format, public CLI interface, deleting user data). The `## Return` / `DECISION: ready | needs-human` / `REASON:` lines kept byte-for-byte.
- `agents/factory-overseer.md`: groom bullet now says to pick the least surprising option and record it as `DECIDED: ...` under Assumptions; return needs-human only when every option is costly to reverse. Nothing else changed.
- `internal/factory/brief_test.go`: added `TestBriefGroomDecides` (copied `TestBriefGroom` setup).

## Tests
- `TestBriefGroomDecides` in `internal/factory/brief_test.go`: proves the groom brief contains `DECIDED:`, `least surprising`, `costly to reverse` and still `DECISION: ready | needs-human`. Failed before the change, passes after.
- `factory test internal/factory/brief_test.go`: PASS.
- `factory gate --item 53 --task 1`: PASS (format, lint, test, build).

## Follow-ups
- None. Retry logic and summary intentionally left untouched (other tasks).
