## Goal
Show agents the `--run` option where it exists, and document `{run}` for setup.
## Read first (only these; use the line ranges)
- `internal/factory/cmd_doc.go:237-260` (verificationBlock): the `focused tests:` line at 254
- `templates/init.md:4-9`: gate command list; the `test_focused` bullet is line 8 (`format_fix` was added at line 7 by 32de64d)
- `internal/factory/brief_test.go:156-185` (`TestVerifyBriefDropsReadFirst`): copy its store setup (`newTestStore(t)`, `addItem`, `s.exec(...)`); no test of verificationBlock exists (`rg -n "focused tests" internal/factory` matches only cmd_doc.go:254)
## Do
- In verificationBlock, record the test_focused cmd while looping over gateRows; if it contains `{run}`, the line becomes "- focused tests: `factory test <test file> [--run <test name>]`"; otherwise keep the current line.
- init.md test_focused bullet (line 8): append "; optionally add `{run}` where a single test name goes (e.g. `go test ./$(dirname {}) -run {run}`, `cargo test {run}`), which `factory test <file> --run <name>` fills".
- Test: add `TestVerificationBlockRunHint` in `internal/factory/brief_test.go` (after `TestVerifyBriefDropsReadFirst`). Seed the gate table with `s.exec("INSERT INTO gate(name,cmd) VALUES('test_focused','go test ./$(dirname {}) -run {run}')")`, call `verificationBlock(s, it, 1)`; assert it contains `--run <test name>`. Then `DELETE FROM gate`, insert test_focused `go test ./$(dirname {})`, and assert the block does not contain `--run`.
## Verify
- `factory test internal/factory/brief_test.go`, then `factory gate`.
## Constraints
- ~25 changed lines. Don't touch agent prompt files or shellRule.
