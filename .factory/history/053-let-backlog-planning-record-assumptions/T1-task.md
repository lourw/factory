## Goal
Change the groom brief's return rule (and the overseer's groom bullet) so open questions get decided and recorded instead of returned as needs-human.

## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:622-660` (`briefGroom`): the return part is the last element of `joinParts`, lines 657-658
- `agents/factory-overseer.md:34-40`: the `groom` bullet (line 37)
- `internal/factory/brief_test.go:78-88` (`TestBriefGroom`): test pattern

## Do
1. In `briefGroom`, replace the text after `REASON: <one line>\n` (currently "Choose needs-human only when the intended behaviour can't be decided ...") with:
   ```
   When the spec leaves a choice open, pick the least surprising option, add it to the spec's Assumptions as `- DECIDED: <choice> (<why>)` (factory write spec), and return ready.
   Choose needs-human only when every option would be costly to reverse (stored data format, public CLI interface, deleting user data); then state the open question in REASON.
   ```
   Keep the `## Return (end your reply with exactly)\nDECISION: ready | needs-human\nREASON: <one line>\n` lines exactly as they are.
2. In `agents/factory-overseer.md`, the groom bullet: replace "Return needs-human only for a product decision you can't make from the spec, code and lessons." with "When a choice is open, pick the least surprising option and record it as `DECIDED: ...` under Assumptions; return needs-human only when every option is costly to reverse." Change nothing else in that file.

## Verify
- Add test `TestBriefGroomDecides` in `internal/factory/brief_test.go` (copy `TestBriefGroom` setup): the output contains `DECIDED:`, `least surprising`, `costly to reverse` and still `DECISION: ready | needs-human`.
- `factory test internal/factory/brief_test.go`, then `factory gate`.

## Constraints
- Expected size: ~15 changed lines across 3 files. Text only.
- Don't touch run.go or the other briefs.

## Out of scope
- The retry logic and summary (other tasks).
