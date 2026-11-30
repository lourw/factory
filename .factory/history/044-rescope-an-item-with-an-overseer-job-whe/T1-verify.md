Verdict: PASS

## AC check
- AC1: ✅ TestBriefRescope seeds T1 verified + T2 blocked (fixes=2, verify doc `- [blocking] boom`, T2 packet) and asserts output contains `Rescope brief`, `**AC1**: x` (acBlock), `fix rounds: 2` (task lines with status/fixes/note), `boom` (blocked task's last-findings section), `--status dropped` (commands block), and `DECISION: rescoped | needs-human`. Dropping any of those sections from briefRescope fails the test; diffstat is `optSection` so no git dependency, as specified. Focused test and `factory gate --item 44 --task 1` (format/lint/test/build) all PASS.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/cmd_doc.go:690`: the die message now lists `rescope` but still omits `groom` (a pre-existing gap, not introduced here; `rescope` itself was correctly added to both the `need` hint at :660 and this message). Scenario: `factory brief bogus 1` prints a kind list missing one valid kind. Cosmetic only.

Scope: diff is 67 insertions across exactly the three packet-named files; run.go untouched; overseer md adds only the `rescope` list entry and one bullet, other bullets unchanged. No debug code left.
