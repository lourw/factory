Verdict: PASS

## AC check
- AC1: ✅ TestBriefJudgeLessons — fixes=1 → brief contains `write lessons --append` and lessons content (`use t.TempDir`); blocking verify doc → brief contains `write lessons --append`. Section text gates appends to a recurring project convention, ONE line (cmd_doc.go:554-557).
- AC2: ✅ Same test asserts the no-friction brief does NOT contain `write lessons --append`; `lessons` stays "" and joinParts drops it (cmd_doc.go:548, 559-566). Not tautological: removing friction detection fails assertions 2-3; always including the section fails assertion 1.

## Evidence
- `factory test internal/factory/brief_test.go` PASS; `factory test TestBriefJudgeLessons` PASS; `factory gate --item 62 --task 1` PASS (format/lint/test/build).
- Blocking-line detection (cmd_doc.go:535-539) is identical to retroDigest's (cmd_retro.go:113-117): trimmed line, `- [blocking]` prefix.
- `s.getDoc("lessons", 0, 0)` is the project-level lessons doc, same as other briefs (cmd_doc.go:447, 500). Empty-doc fallback `(none yet)` inlined per packet (no orNone exists).
- Scope: only briefJudge + one new test; Commands/Return text untouched; run.go/judgeJob/briefRescope not modified.

## Findings
- [nit] cmd_doc.go:556: message reads "Some tasks needed fix rounds." even when friction came only from a blocking finding with zero fix rounds. Packet-specified wording; harmless.
- [nit] cmd_doc.go:549-553: the `(none yet)` fallback branch is not exercised by the test; the packet's Verify section didn't require it.

VERDICT: PASS
TASK: T1
BLOCKING: 0
TOP: none
