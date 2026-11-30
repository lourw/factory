Verdict: PASS

## AC check
- AC1: ✅ TestUsageStyledStripsToPlain asserts plain != styled, tui.Strip(styled) == plain, and styled contains "\x1b[1;36m". Verified composition: Bold.Add(Cyan) == "1;36" (style.go:31-38), Style.S wraps in "\x1b[1;36m…\x1b[0m" (style.go:23-28), and tui.Strip's CSI regex (width.go:9-14) removes those sequences. helpLine pads before styling (main.go:189), splits usage at first ": " and reconstructs exactly: usage[:i] + ":" + " " + usage[i+2:] == usage (main.go:190-191). Heading bold (main.go:199-203), more: gray (main.go:219). Test is not tautological: dropping styling fails assert 1; padding after styling fails the strip equality; cyan-only fails the \x1b[1;36m check.
- AC2: ✅ Plain path is byte-identical by construction: st returns text unchanged when !styled (ui.go:16-17), so headings/more reduce to the old literals; plain helpLine is the old fmt.Sprintf("  %-10s %s", …) and fmt.Println adds the same "\n" (main.go:186-187, 213). Full package suite (golden-output tests included) passes.

Ran: factory test TestUsageStyled → PASS; factory gate --item 36 --task 1 → PASS (format, lint, test, build).

## Findings
- [nit] `internal/factory/factory_test.go:1056`: only the bold-cyan command name is asserted by escape code; a regression swapping the heading's Bold for another color or the more: line's Gray for another color would still pass (strip equality is color-blind). Packet prescribed exactly this test, so compliant; adding contains-checks for "\x1b[1musage:" and "\x1b[90mmore:" would tighten it.
