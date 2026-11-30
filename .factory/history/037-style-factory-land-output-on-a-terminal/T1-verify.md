Verdict: PASS

## AC check
- AC1: ✅ TestLandLines (land_test.go:119-145) with withStyled(t,true) asserts each of the four lines contains "\x1b[" and tui.Strip(got) equals the exact plain line; colors verified in code at git.go:310-324 (green whole line + Green.Add(Bold) sha, green pushed, yellow diverged, gray up-to-date).
- AC2: ✅ TestLandLines with withStyled(t,false) asserts byte-exact plain strings; call sites preserve byte-identical output (logf("%s",…) via cmdLand's Printf(format+"\n"), git.go:419; fmt.Println single operand ≡ old Printf at git.go:429). run.go:145 tui.Strip keeps factory run logs plain.

## Findings (FAIL only if at least one is blocking)
- [nit] `internal/factory/land_test.go:136-144`: styled assertions only check "contains an escape sequence" + strip-equality, not the exact SGR codes. Scenario: divergedLine's tui.Yellow flipped to tui.Red still passes the test. Not blocking — the packet's Verify section prescribed exactly this test, and the correct colors are present in git.go:311-323.

Notes: scope respected (gate summary git.go:370, run-active 406, run-ended 410 left plain; only git.go + land_test.go touched, ~52 lines incl. packet-prescribed test). gofmt/lint clean via gate. `factory test 'TestLand'` PASS; `factory gate --item 37 --task 1` PASS (format, lint, test, build).
