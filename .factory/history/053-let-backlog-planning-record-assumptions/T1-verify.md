Verdict: PASS

## AC check
- AC1: ✅ TestBriefGroomDecides asserts `DECIDED:`, `least surprising`, `costly to reverse` and `DECISION: ready | needs-human` in briefGroom output; brief text (cmd_doc.go:658-659) tells the overseer to pick the least surprising option, record `- DECIDED: <choice> (<why>)` in Assumptions via `factory write spec`, return ready, and reserve needs-human for costly-to-reverse choices.

## Evidence
- `factory test internal/factory/brief_test.go` → PASS.
- `factory gate --item 53 --task 1` → PASS (format, lint, test, build).
- Non-tautology: `rg` shows the three decision phrases exist only at cmd_doc.go:658-659 (groom return block); reverting the text fails the new test.
- Return header lines (`## Return (end your reply with exactly)` / `DECISION: ready | needs-human` / `REASON: <one line>`) kept verbatim, as the packet required.
- agents/factory-overseer.md:37 groom bullet replaced with the exact packet wording; diffstat confirms nothing else changed in that file.
- Scope: 3 files, 15 insertions / 2 deletions — matches "~15 changed lines, text only"; run.go and other briefs untouched.

## Findings
- None blocking. No leftover debug code, no unhandled paths (text-only change).
