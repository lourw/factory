Status: done
Gate: PASS (format, lint, test, build)
## Changed
- `internal/factory/cmd_doc.go`: verificationBlock records the test_focused cmd while looping gateRows (`runHint = strings.Contains(g.Cmd, "{run}")`); when set, the focused-tests line becomes "- focused tests: `factory test <test file> [--run <test name>]`", otherwise the existing line is kept.
- `templates/init.md`: test_focused bullet now documents the optional `{run}` placeholder with `go test ./$(dirname {}) -run {run}` / `cargo test {run}` examples and the `factory test <file> --run <name>` usage.
## Tests
- `TestVerificationBlockRunHint` in `internal/factory/brief_test.go`: seeds the gate table with a `{run}` test_focused and asserts the verification block advertises `--run <test name>`; then reseeds without `{run}` and asserts `--run` is absent. Failed before the change (missing hint), passes after.
- `factory test internal/factory/brief_test.go`: PASS. `factory gate --item 84 --task 2`: PASS (format, lint, test, build).
## Follow-ups
- The test summary prints log paths as `.factory/logs/...` which resolve under the main project dir, not the worktree; found the log at /home/lourw/projects/factory/.factory/logs/. Cosmetic path-clarity issue only; out of scope here.
